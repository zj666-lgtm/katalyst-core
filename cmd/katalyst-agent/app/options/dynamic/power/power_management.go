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

package power

import (
	cliflag "k8s.io/component-base/cli/flag"

	powerconf "github.com/kubewharf/katalyst-core/pkg/config/agent/dynamic/power"
)

// by default to keep backward compatible unless the default profile enables otherwise
const (
	defaultOptionDisablePowerAdvisor      = false
	defaultOptionDisablePowerCapping      = false
	defaultOptionPowerReductionRatio      = 10
	defaultOptionEnableGPUPowerManagement = false
	defaultOptionCapStepPercent           = 2
)

type PowerOptions struct {
	DisablePowerAdvisor bool
	DisablePowerCapping bool

	// PowerReductionRatio is the percentage ratio the power usage is allowed to reduce
	PowerReductionRatio int

	// EnableGPUPowerManagement enables GPU power management on nodes with accelerators
	EnableGPUPowerManagement bool

	// CapStepPercent is the percentage of the power above budget GPU power capping cuts in each round
	CapStepPercent int
}

func NewPowerOptions() *PowerOptions {
	return &PowerOptions{
		DisablePowerAdvisor:      defaultOptionDisablePowerAdvisor,
		DisablePowerCapping:      defaultOptionDisablePowerCapping,
		PowerReductionRatio:      defaultOptionPowerReductionRatio,
		EnableGPUPowerManagement: defaultOptionEnableGPUPowerManagement,
		CapStepPercent:           defaultOptionCapStepPercent,
	}
}

func (o *PowerOptions) AddFlags(fss *cliflag.NamedFlagSets) {
	fs := fss.FlagSet("power-management")
	fs.BoolVar(&o.DisablePowerCapping, "disable-power-capping", o.DisablePowerCapping, "disable power capping")
	fs.BoolVar(&o.DisablePowerAdvisor, "disable-power-advisor", o.DisablePowerAdvisor, "disable power advisor")
	fs.IntVar(&o.PowerReductionRatio, "power-reduction-ratio", o.PowerReductionRatio, "allowed power reduction percentage")
	fs.BoolVar(&o.EnableGPUPowerManagement, "enable-gpu-power-management", o.EnableGPUPowerManagement,
		"enable gpu power management on nodes with accelerators, where cpu power management never runs")
	fs.IntVar(&o.CapStepPercent, "cap-step-percent", o.CapStepPercent,
		"percentage of the power above budget to cut in each round of gpu power capping")
}

func (o *PowerOptions) ApplyTo(c *powerconf.PowerManagementConfiguration) error {
	c.DisablePowerCapping = o.DisablePowerCapping
	c.DisablePowerAdvisor = o.DisablePowerAdvisor
	c.PowerReductionRatio = o.PowerReductionRatio
	c.EnableGPUPowerManagement = o.EnableGPUPowerManagement
	c.CapStepPercent = o.CapStepPercent
	return nil
}
