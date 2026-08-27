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
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/gpupoweraware/capper"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/gpupoweraware/plan"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/poweraware/spec"
	"github.com/kubewharf/katalyst-core/pkg/config/agent/dynamic"
	"github.com/kubewharf/katalyst-core/pkg/config/agent/dynamic/power"
)

type fakeSpecFetcher struct {
	called bool
}

func (f *fakeSpecFetcher) GetPowerSpec(_ context.Context) (*spec.PowerSpec, error) {
	f.called = true
	return &spec.PowerSpec{Alert: spec.PowerAlertP0, Budget: 1000}, nil
}

type fakePowerReader struct {
	called bool
	err    error
}

func (f *fakePowerReader) Start() error { return nil }

func (f *fakePowerReader) GetTotalPower(_ context.Context) (int, error) {
	f.called = true
	if f.err != nil {
		return 0, f.err
	}
	return 1200, nil
}

type fakePlanner struct {
	plan *plan.PowerPlan
}

func (f *fakePlanner) GetPlan(_ *spec.PowerSpec, _ capper.Level, _ int) (*plan.PowerPlan, error) {
	return f.plan, nil
}

type fakeCapper struct {
	capper.PowerCapper
	resetCalls int
	capCalls   int
}

func (f *fakeCapper) Reset() { f.resetCalls++ }

func (f *fakeCapper) CapWithLevel(_ context.Context, _ capper.Level, _, _ int) { f.capCalls++ }

func newDynamicConf(enableGPU, disableAdvisor, disableCapping bool) *dynamic.DynamicAgentConfiguration {
	dynamicConf := dynamic.NewDynamicAgentConfiguration()
	conf := dynamicConf.GetDynamicConfiguration()
	conf.EnableGPUPowerManagement = enableGPU
	conf.DisablePowerAdvisor = disableAdvisor
	conf.DisablePowerCapping = disableCapping
	dynamicConf.SetDynamicConfiguration(conf)
	return dynamicConf
}

var capPlan = &plan.PowerPlan{Op: plan.OpCap, Level: capper.LevelDecode, Target: 1100}

func Test_gpuAdvisor_runOnce(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		enableGPU      bool
		disableAdvisor bool
		disableCapping bool
		inCap          bool
		plan           *plan.PowerPlan
		wantRead       bool
		wantResets     int
		wantCaps       int
		wantInCap      bool
	}{
		{
			name:      "cpu owns the node and nothing was capped",
			enableGPU: false,
		},
		{
			name:       "cpu takes the node back from a capping gpu advisor",
			enableGPU:  false,
			inCap:      true,
			wantResets: 1,
		},
		{
			name:           "power advisor disabled resets existing cap",
			enableGPU:      true,
			disableAdvisor: true,
			inCap:          true,
			wantResets:     1,
		},
		{
			name:           "power capping disabled resets cap even without a plan",
			enableGPU:      true,
			disableCapping: true,
			inCap:          true,
			plan:           nil,
			wantRead:       true,
			wantResets:     1,
		},
		{
			name:           "power capping disabled only reports the plan",
			enableGPU:      true,
			disableCapping: true,
			plan:           capPlan,
			wantRead:       true,
		},
		{
			name:      "enabled gpu advisor caps",
			enableGPU: true,
			plan:      capPlan,
			wantRead:  true,
			wantCaps:  1,
			wantInCap: true,
		},
		{
			name:       "enabled gpu advisor delivers reset plan",
			enableGPU:  true,
			inCap:      true,
			plan:       &plan.PowerPlan{Op: plan.OpReset, Level: capper.LevelAll},
			wantRead:   true,
			wantResets: 1,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			specFetcher := &fakeSpecFetcher{}
			powerReader := &fakePowerReader{}
			powerCapper := &fakeCapper{}
			g := &gpuAdvisor{
				dynamicConf: newDynamicConf(tt.enableGPU, tt.disableAdvisor, tt.disableCapping),
				specFetcher: specFetcher,
				powerReader: powerReader,
				planner:     &fakePlanner{plan: tt.plan},
				capper:      powerCapper,
				inCap:       tt.inCap,
			}

			g.runOnce(context.TODO())

			assert.Equal(t, tt.wantRead, specFetcher.called, "spec fetched")
			assert.Equal(t, tt.wantRead, powerReader.called, "gpu power read")
			assert.Equal(t, tt.wantResets, powerCapper.resetCalls, "capper resets")
			assert.Equal(t, tt.wantCaps, powerCapper.capCalls, "capper caps")
			assert.Equal(t, tt.wantInCap, g.inCap, "in cap state")
		})
	}
}

// scriptedSpecFetcher reports the given alert, which the test changes as it goes.
type scriptedSpecFetcher struct {
	alert spec.PowerAlert
}

func (f *scriptedSpecFetcher) GetPowerSpec(_ context.Context) (*spec.PowerSpec, error) {
	if f.alert == spec.PowerAlertOK {
		// what spec fetcher reports once the alert annotation is gone
		return &spec.PowerSpec{Alert: spec.PowerAlertOK, Budget: 0}, nil
	}
	return &spec.PowerSpec{Alert: f.alert, Budget: 1000}, nil
}

func Test_gpuAdvisor_runOnce_followsAlertLevels(t *testing.T) {
	t.Parallel()

	fetcher := &scriptedSpecFetcher{alert: spec.PowerAlertP0}
	powerCapper := &fakeCapper{}
	g := &gpuAdvisor{
		dynamicConf: newDynamicConf(true, false, false),
		specFetcher: fetcher,
		powerReader: &fakePowerReader{},
		planner:     plan.New(nil),
		capper:      powerCapper,
	}

	g.runOnce(context.TODO())
	assert.Equal(t, 1, powerCapper.capCalls)
	assert.True(t, g.inCap)

	// p1 neither lowers power further nor lifts the cap
	fetcher.alert = spec.PowerAlertP1
	g.runOnce(context.TODO())
	assert.Equal(t, 1, powerCapper.capCalls)
	assert.Equal(t, 0, powerCapper.resetCalls)
	assert.True(t, g.inCap)

	// the alert is gone: the cap is lifted once, and nothing is lowered towards the zero budget
	fetcher.alert = spec.PowerAlertOK
	g.runOnce(context.TODO())
	g.runOnce(context.TODO())
	assert.Equal(t, 1, powerCapper.resetCalls)
	assert.Equal(t, 1, powerCapper.capCalls)
	assert.False(t, g.inCap)
}

func Test_gpuAdvisor_runOnce_withoutPowerReading(t *testing.T) {
	t.Parallel()

	fetcher := &scriptedSpecFetcher{alert: spec.PowerAlertP0}
	powerReader := &fakePowerReader{}
	powerCapper := &fakeCapper{}
	g := &gpuAdvisor{
		dynamicConf: newDynamicConf(true, false, false),
		specFetcher: fetcher,
		powerReader: powerReader,
		planner:     plan.New(nil),
		capper:      powerCapper,
	}

	g.runOnce(context.TODO())
	assert.Equal(t, 1, powerCapper.capCalls)
	assert.True(t, g.inCap)

	// without a power reading nothing is lowered any further, and the cap stays
	powerReader.err = errors.New("no fresh gpu power usage in metric store")
	g.runOnce(context.TODO())
	assert.Equal(t, 1, powerCapper.capCalls)
	assert.Equal(t, 0, powerCapper.resetCalls)
	assert.True(t, g.inCap)

	// the cap is still lifted once the alert is gone
	fetcher.alert = spec.PowerAlertOK
	g.runOnce(context.TODO())
	assert.Equal(t, 1, powerCapper.resetCalls)
	assert.Equal(t, 1, powerCapper.capCalls)
	assert.False(t, g.inCap)
}

func Test_gpuAdvisor_runOnce_resetsOnlyOnceWhenStandingDown(t *testing.T) {
	t.Parallel()

	dynamicConf := newDynamicConf(true, false, false)
	powerCapper := &fakeCapper{}
	g := &gpuAdvisor{
		dynamicConf: dynamicConf,
		specFetcher: &fakeSpecFetcher{},
		powerReader: &fakePowerReader{},
		planner:     &fakePlanner{plan: capPlan},
		capper:      powerCapper,
	}

	g.runOnce(context.TODO())
	assert.Equal(t, 1, powerCapper.capCalls)
	assert.True(t, g.inCap)

	// cpu takes the node back: the cap is lifted once, then the advisor keeps quiet
	dynamicConf.SetDynamicConfiguration(newDynamicConf(false, false, false).GetDynamicConfiguration())
	g.runOnce(context.TODO())
	g.runOnce(context.TODO())
	assert.Equal(t, 1, powerCapper.resetCalls)
	assert.Equal(t, 1, powerCapper.capCalls)
	assert.False(t, g.inCap)

	// gpu is handed the node again and resumes capping
	dynamicConf.SetDynamicConfiguration(newDynamicConf(true, false, false).GetDynamicConfiguration())
	g.runOnce(context.TODO())
	assert.Equal(t, 2, powerCapper.capCalls)
	assert.True(t, g.inCap)
}

func Test_gpuAdvisor_runOnce_offWithoutConfiguration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		dynamicConf func() *dynamic.DynamicAgentConfiguration
	}{
		{
			name:        "no dynamic config",
			dynamicConf: func() *dynamic.DynamicAgentConfiguration { return nil },
		},
		{
			name: "no power management config",
			dynamicConf: func() *dynamic.DynamicAgentConfiguration {
				dynamicConf := dynamic.NewDynamicAgentConfiguration()
				conf := dynamicConf.GetDynamicConfiguration()
				conf.PowerManagementConfiguration = nil
				dynamicConf.SetDynamicConfiguration(conf)
				return dynamicConf
			},
		},
		{
			name: "switch left at its default",
			dynamicConf: func() *dynamic.DynamicAgentConfiguration {
				dynamicConf := dynamic.NewDynamicAgentConfiguration()
				conf := dynamicConf.GetDynamicConfiguration()
				conf.DisablePowerAdvisor = false
				conf.DisablePowerCapping = false
				dynamicConf.SetDynamicConfiguration(conf)
				return dynamicConf
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			specFetcher := &fakeSpecFetcher{}
			powerCapper := &fakeCapper{}
			g := &gpuAdvisor{
				dynamicConf: tt.dynamicConf(),
				specFetcher: specFetcher,
				powerReader: &fakePowerReader{},
				planner:     &fakePlanner{plan: capPlan},
				capper:      powerCapper,
				inCap:       true,
			}

			g.runOnce(context.TODO())
			g.runOnce(context.TODO())

			// stays off, lifting a cap left over once
			assert.False(t, specFetcher.called)
			assert.Equal(t, 0, powerCapper.capCalls)
			assert.Equal(t, 1, powerCapper.resetCalls)
			assert.False(t, g.inCap)
		})
	}
}

func Test_gpuAdvisor_shouldStandDown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		dynamicConf   *dynamic.DynamicAgentConfiguration
		wantStandDown bool
		wantReason    string
	}{
		{
			name:          "no configuration",
			wantStandDown: true,
			wantReason:    "gpu power management is not enabled",
		},
		{
			name:          "gpu power management not enabled",
			dynamicConf:   newDynamicConf(false, false, false),
			wantStandDown: true,
			wantReason:    "gpu power management is not enabled",
		},
		{
			name:          "power advisor disabled",
			dynamicConf:   newDynamicConf(true, true, false),
			wantStandDown: true,
			wantReason:    "power advisor is disabled",
		},
		{
			name:        "enabled, with power capping disabled",
			dynamicConf: newDynamicConf(true, false, true),
		},
		{
			name:        "enabled",
			dynamicConf: newDynamicConf(true, false, false),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			standDown, reason := (&gpuAdvisor{dynamicConf: tt.dynamicConf}).shouldStandDown()
			assert.Equal(t, tt.wantStandDown, standDown)
			assert.Equal(t, tt.wantReason, reason)
		})
	}
}

func Test_gpuAdvisor_capStepPercent(t *testing.T) {
	t.Parallel()

	assert.Equal(t, power.DefaultCapStepPercent, (&gpuAdvisor{}).capStepPercent())

	dynamicConf := newDynamicConf(true, false, false)
	conf := dynamicConf.GetDynamicConfiguration()
	conf.CapStepPercent = 7
	dynamicConf.SetDynamicConfiguration(conf)
	assert.Equal(t, 7, (&gpuAdvisor{dynamicConf: dynamicConf}).capStepPercent())
}
