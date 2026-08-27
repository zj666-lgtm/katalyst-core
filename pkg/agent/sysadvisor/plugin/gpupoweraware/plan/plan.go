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

package plan

import (
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/gpupoweraware/capper"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/poweraware/spec"
	"github.com/kubewharf/katalyst-core/pkg/util/general"
)

// defaultStepPercent is the percentage of the power above budget to cut each round, unless configured otherwise
const defaultStepPercent = 2

// op codes of PowerPlan, telling the advisor which capper action to take.
const (
	OpCap   = "cap"
	OpReset = "reset"
)

type PowerPlan struct {
	Op     string
	Level  capper.Level
	Target int
}

type Planner interface {
	GetPlan(spec *spec.PowerSpec, levelHint capper.Level, currTotalPower int) (*PowerPlan, error)
}

type linearPlanner struct {
	// stepPercent returns the percentage of the power above budget to cut each round; it is read on every round
	// to follow dynamic config, and nil takes defaultStepPercent
	stepPercent func() int
}

// getKp is the fraction of the power above budget to cut this round, kept within (0, 1].
func (l *linearPlanner) getKp() float64 {
	percent := defaultStepPercent
	if l.stepPercent != nil {
		percent = l.stepPercent()
		if percent < 1 {
			percent = 1
		} else if percent > 100 {
			percent = 100
		}
	}
	return float64(percent) / 100
}

func (l *linearPlanner) GetPlan(spec *spec.PowerSpec, levelHint capper.Level, currTotalPower int) (*PowerPlan, error) {
	if isAlertCleared(spec) {
		return l.getResetPlan(), nil
	}

	if !isThrottleAlert(spec.Alert) {
		general.InfofV(6, "alert %s does not lower power, keep current limits", spec.Alert)
		return nil, nil
	}

	if spec.Budget < currTotalPower {
		return l.getThrottlePlan(spec.Budget, currTotalPower, levelHint), nil
	}

	general.InfofV(6, "already below budget, no need to throttle")
	return nil, nil
}

// isAlertCleared tells whether no power alert is in force, which spec fetcher reports as PowerAlertOK.
func isAlertCleared(powerSpec *spec.PowerSpec) bool {
	return powerSpec == nil || powerSpec.Alert == spec.PowerAlertOK
}

// isThrottleAlert tells whether the alert level asks for lowering power; s0 and p0 do, and any other level,
// known or not, leaves the limits in place.
func isThrottleAlert(alert spec.PowerAlert) bool {
	return alert == spec.PowerAlertS0 || alert == spec.PowerAlertP0
}

// getThrottlePlan lowers the target by a fraction kp of the delta above budget.
func (l *linearPlanner) getThrottlePlan(budget, current int, levelHint capper.Level) *PowerPlan {
	delta := float64(current - budget)
	toDecrease := int(delta * l.getKp())
	if toDecrease <= 0 {
		// a small overshoot truncates to a zero step; take 1 watt so the loop still converges.
		// a negative step is no good either - it would raise the target above current power,
		// capping higher the more we overshoot.
		toDecrease = 1
	}

	target := current - toDecrease
	return &PowerPlan{
		Op:     OpCap,
		Level:  levelHint,
		Target: target,
	}
}

func (l *linearPlanner) getResetPlan() *PowerPlan {
	return &PowerPlan{
		Op:     OpReset,
		Level:  capper.LevelAll,
		Target: 0,
	}
}

type persistentPlanner struct {
	innerPlanner Planner
	priorPlan    *PowerPlan
}

func (p *persistentPlanner) GetPlan(spec *spec.PowerSpec, levelHint capper.Level, currTotalPower int) (*PowerPlan, error) {
	if isAlertCleared(spec) {
		if p.priorPlan != nil && p.priorPlan.Op == OpReset {
			return nil, nil
		}
	}

	powerPlan, err := p.innerPlanner.GetPlan(spec, levelHint, currTotalPower)
	if err == nil {
		p.priorPlan = powerPlan
	}
	return powerPlan, err
}

// New creates a planner; stepPercent tells the percentage of the power above budget to cut each round.
func New(stepPercent func() int) Planner {
	return &persistentPlanner{
		innerPlanner: &linearPlanner{
			stepPercent: stepPercent,
		},
	}
}
