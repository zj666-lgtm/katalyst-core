/*
Copyright 2022 The Katalyst Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package advisor

import (
	"context"
	"time"

	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/util/wait"

	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/gpupoweraware/capper"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/gpupoweraware/plan"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/gpupoweraware/reader"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/poweraware/spec"
	"github.com/kubewharf/katalyst-core/pkg/config/agent/dynamic"
	"github.com/kubewharf/katalyst-core/pkg/config/agent/dynamic/power"
	"github.com/kubewharf/katalyst-core/pkg/util/general"
)

const (
	intervalRunOnce = time.Second * 3
)

type Advisor interface {
	Init() error
	Run(ctx context.Context)
}

type gpuAdvisor struct {
	dryRun      bool
	dynamicConf *dynamic.DynamicAgentConfiguration
	specFetcher spec.SpecFetcher
	powerReader reader.PowerReader
	planner     plan.Planner
	capper      capper.PowerCapper

	// priorPlan is the last plan logged in dry run, to throttle duplicate logs
	priorPlan plan.PowerPlan
	// inCap tells a cap instruction has been handed to the capper and not reset since
	inCap bool
}

func (g *gpuAdvisor) Init() error {
	// todo: build gpu power reader
	return nil
}

func (g *gpuAdvisor) Run(ctx context.Context) {
	general.Infof("pap-gpu: advisor Run, dryRun %v", g.dryRun)

	if err := g.start(); err != nil {
		general.Errorf("pap-gpu: advisor Run failed to start: %v", err)
		return
	}
	general.Infof("pap-gpu: advisor Run started")

	defer g.close()

	wait.Until(func() { g.runOnce(ctx) }, intervalRunOnce, ctx.Done())
	general.Infof("pap-gpu: advisor Run exited")
}

func (g *gpuAdvisor) runOnce(ctx context.Context) {
	general.InfofV(6, "pap-gpu: advisor: runOnce once begin")

	// checked ahead of everything else, so a disabled advisor reads neither power spec nor gpu power
	if standDown, reason := g.shouldStandDown(); standDown {
		g.resetIfCapped(reason)
		general.InfofV(6, "pap-gpu: advisor: %s, skipping run", reason)
		return
	}
	// with power capping disabled the plan is still worked out below, but only to be reported
	if g.isCappingDisabled() {
		g.resetIfCapped("power capping is disabled")
	}

	powerSpec, err := g.specFetcher.GetPowerSpec(ctx)
	if err != nil {
		general.Warningf("pap-gpu: advisor: failed to runOnce once: %v", err)
		return
	}

	totalPower, err := g.powerReader.GetTotalPower(ctx)
	if err != nil {
		general.Warningf("pap-gpu: advisor: failed to get gpu power, nothing is to lower in this round: %v", err)
		// zero power keeps the planner from lowering anything, while a cleared alert still lifts the cap
		totalPower = 0
	}

	// todo: support arg-provided level hint
	powerPlan, err := g.planner.GetPlan(powerSpec, capper.LevelDecode, totalPower)
	if err != nil {
		general.Warningf("pap-gpu: advisor: failed to runOnce once: %v", err)
		return
	}

	general.InfofV(6, "pap-gpu: advisor: get power powerSpec %v", *powerSpec)
	general.InfofV(6, "pap-gpu: advisor: get current total power %v", totalPower)

	// planner returns a nil plan when no action is needed, e.g. already below budget,
	// or the reset has been delivered in a previous round; nothing to do in that case.
	if powerPlan == nil {
		general.InfofV(6, "pap-gpu: advisor: no power plan is needed; skip capping")
		return
	}

	general.InfofV(6, "pap-gpu: advisor: decide power plan %v", *powerPlan)

	// in dry run, or with power capping disabled, the plan is only reported, never handed to the capper
	if g.dryRun || g.isCappingDisabled() {
		if *powerPlan != g.priorPlan {
			general.Infof("pap-gpu: advisor: plan not delivered (dry run %v, power capping disabled %v): %+v",
				g.dryRun, g.isCappingDisabled(), *powerPlan)
			g.priorPlan = *powerPlan
		}
		return
	}

	// the plan op decides which capper action to take; a reset plan must go through Reset(),
	// otherwise it would be delivered as a cap instruction towards the plan's zero target.
	// [zj]TODO: Test on Reset Case
	switch powerPlan.Op {
	case plan.OpReset:
		g.capper.Reset()
		g.inCap = false
	case plan.OpCap:
		g.capper.CapWithLevel(ctx, powerPlan.Level, powerPlan.Target, totalPower)
		g.inCap = true
	default:
		general.Warningf("pap-gpu: advisor: unknown power plan op %q; skip capping", powerPlan.Op)
	}

	general.InfofV(6, "pap-gpu: advisor: runOnce once end")
}

// powerConf returns the power management configuration, or nil when there is none to go by.
func (g *gpuAdvisor) powerConf() *power.PowerManagementConfiguration {
	if g.dynamicConf == nil {
		return nil
	}
	conf := g.dynamicConf.GetDynamicConfiguration()
	if conf == nil {
		return nil
	}
	return conf.PowerManagementConfiguration
}

// shouldStandDown tells whether the advisor should skip this round, and why.
// gpu power management is off unless enabled explicitly, so is it without any configuration to go by.
func (g *gpuAdvisor) shouldStandDown() (bool, string) {
	conf := g.powerConf()
	switch {
	case conf == nil || !conf.EnableGPUPowerManagement:
		return true, "gpu power management is not enabled"
	case conf.DisablePowerAdvisor:
		return true, "power advisor is disabled"
	default:
		return false, ""
	}
}

func (g *gpuAdvisor) isCappingDisabled() bool {
	conf := g.powerConf()
	return conf == nil || conf.DisablePowerCapping
}

// capStepPercent is the percentage of the power above budget to cut each round, the default without configuration.
func (g *gpuAdvisor) capStepPercent() int {
	if conf := g.powerConf(); conf != nil {
		return conf.CapStepPercent
	}
	return power.DefaultCapStepPercent
}

// resetIfCapped lifts the cap once when the advisor stops capping, so cards are not left throttled.
func (g *gpuAdvisor) resetIfCapped(reason string) {
	if !g.inCap {
		return
	}

	general.Infof("pap-gpu: advisor: %s, resetting gpu power limits", reason)
	g.capper.Reset()
	g.inCap = false
}

func (g *gpuAdvisor) start() error {
	general.Infof("gpu-pap: gpuAdvisor.start() calling capper.Start()...")
	if err := g.capper.Start(); err != nil {
		general.Errorf("gpu-pap: capper.Start() failed: %v", err)
		return errors.Wrap(err, "power capper start failed")
	}
	general.Infof("gpu-pap: advisor: capper.Start() succeeded")

	general.Infof("gpu-pap: gpuAdvisor.start() calling powerReader.Start()...")
	if err := g.powerReader.Start(); err != nil {
		return errors.Wrap(err, "power reader start failed")
	}
	general.Infof("gpu-pap: advisor: powerReader.Start() succeeded")

	general.Infof("gpu-pap: gpuAdvisor.start() done")
	return nil
}

func (g *gpuAdvisor) close() {
	// to impl
}

func New(dryRun bool, dynamicConf *dynamic.DynamicAgentConfiguration, specFetcher spec.SpecFetcher,
	powerReader reader.PowerReader, powerCapper capper.PowerCapper,
) (Advisor, error) {
	g := &gpuAdvisor{
		dryRun:      dryRun,
		dynamicConf: dynamicConf,
		specFetcher: specFetcher,
		powerReader: powerReader,
		capper:      powerCapper,
	}
	g.planner = plan.New(g.capStepPercent)
	return g, nil
}
