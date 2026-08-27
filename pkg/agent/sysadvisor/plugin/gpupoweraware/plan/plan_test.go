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
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/gpupoweraware/capper"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/poweraware/spec"
)

func stepOf(percent int) func() int {
	return func() int { return percent }
}

func Test_linearPlanner_GetPlan(t *testing.T) {
	t.Parallel()

	alert := &spec.PowerSpec{Alert: spec.PowerAlertP0, Budget: 1000}

	tests := []struct {
		name        string
		stepPercent func() int
		spec        *spec.PowerSpec
		current     int
		want        *PowerPlan
	}{
		{
			name:    "default step cuts 2 percent of the excess",
			spec:    alert,
			current: 1500,
			want:    &PowerPlan{Op: OpCap, Level: capper.LevelDecode, Target: 1490},
		},
		{
			name:        "configured step cuts its percent of the excess",
			stepPercent: stepOf(10),
			spec:        alert,
			current:     1500,
			want:        &PowerPlan{Op: OpCap, Level: capper.LevelDecode, Target: 1450},
		},
		{
			name:        "step below 1 percent is taken as 1",
			stepPercent: stepOf(0),
			spec:        alert,
			current:     1500,
			want:        &PowerPlan{Op: OpCap, Level: capper.LevelDecode, Target: 1495},
		},
		{
			name:        "step above 100 percent is taken as 100",
			stepPercent: stepOf(150),
			spec:        alert,
			current:     1500,
			want:        &PowerPlan{Op: OpCap, Level: capper.LevelDecode, Target: 1000},
		},
		{
			name:    "small excess still steps by 1 watt",
			spec:    alert,
			current: 1010,
			want:    &PowerPlan{Op: OpCap, Level: capper.LevelDecode, Target: 1009},
		},
		{
			name:    "below budget needs no plan",
			spec:    alert,
			current: 900,
			want:    nil,
		},
		{
			name:    "s0 throttles as p0 does",
			spec:    &spec.PowerSpec{Alert: spec.PowerAlertS0, Budget: 1000},
			current: 1500,
			want:    &PowerPlan{Op: OpCap, Level: capper.LevelDecode, Target: 1490},
		},
		{
			name:    "p1 keeps current limits",
			spec:    &spec.PowerSpec{Alert: spec.PowerAlertP1, Budget: 1000},
			current: 1500,
			want:    nil,
		},
		{
			name:    "p2 keeps current limits",
			spec:    &spec.PowerSpec{Alert: spec.PowerAlertP2, Budget: 1000},
			current: 1500,
			want:    nil,
		},
		{
			name:    "unknown level keeps current limits",
			spec:    &spec.PowerSpec{Alert: spec.PowerAlert("p3"), Budget: 1000},
			current: 1500,
			want:    nil,
		},
		{
			name:    "cleared alert resets instead of throttling towards its zero budget",
			spec:    &spec.PowerSpec{Alert: spec.PowerAlertOK, Budget: 0},
			current: 1500,
			want:    &PowerPlan{Op: OpReset, Level: capper.LevelAll},
		},
		{
			name:    "no spec resets",
			spec:    nil,
			current: 1500,
			want:    &PowerPlan{Op: OpReset, Level: capper.LevelAll},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			l := &linearPlanner{stepPercent: tt.stepPercent}
			got, err := l.GetPlan(tt.spec, capper.LevelDecode, tt.current)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_planner_followsDynamicStepPercent(t *testing.T) {
	t.Parallel()

	percent := 2
	p := New(func() int { return percent })
	alert := &spec.PowerSpec{Alert: spec.PowerAlertP0, Budget: 1000}

	got, err := p.GetPlan(alert, capper.LevelDecode, 1500)
	assert.NoError(t, err)
	assert.Equal(t, 1490, got.Target)

	// a step raised by kcc takes effect on the next round
	percent = 20
	got, err = p.GetPlan(alert, capper.LevelDecode, 1500)
	assert.NoError(t, err)
	assert.Equal(t, 1400, got.Target)
}

func Test_persistentPlanner_resetsOnlyOnce(t *testing.T) {
	t.Parallel()

	p := New(nil)
	cleared := &spec.PowerSpec{Alert: spec.PowerAlertOK}

	got, err := p.GetPlan(cleared, capper.LevelDecode, 1500)
	assert.NoError(t, err)
	assert.Equal(t, OpReset, got.Op)

	got, err = p.GetPlan(cleared, capper.LevelDecode, 1500)
	assert.NoError(t, err)
	assert.Nil(t, got)
}

func Test_persistentPlanner_resetsAfterAlertCleared(t *testing.T) {
	t.Parallel()

	cleared := &spec.PowerSpec{Alert: spec.PowerAlertOK}
	p0 := &spec.PowerSpec{Alert: spec.PowerAlertP0, Budget: 1000}
	p1 := &spec.PowerSpec{Alert: spec.PowerAlertP1, Budget: 1000}

	tests := []struct {
		name  string
		specs []*spec.PowerSpec
	}{
		{name: "cleared right from p0", specs: []*spec.PowerSpec{p0}},
		{name: "cleared after keeping limits at p1", specs: []*spec.PowerSpec{p0, p1}},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := New(nil)
			for _, s := range tt.specs {
				_, err := p.GetPlan(s, capper.LevelDecode, 1500)
				assert.NoError(t, err)
			}

			got, err := p.GetPlan(cleared, capper.LevelDecode, 1500)
			assert.NoError(t, err)
			assert.Equal(t, OpReset, got.Op)
		})
	}
}
