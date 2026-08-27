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
	"k8s.io/klog/v2"

	"github.com/kubewharf/katalyst-core/pkg/config/agent/dynamic/crd"
	"github.com/kubewharf/katalyst-core/pkg/util/general"
)

const (
	DefaultDisablePowerAdvisor      = true
	DefaultDisablePowerCapping      = true
	DefaultPowerReductionRatio      = 10
	DefaultEnableGPUPowerManagement = false
	DefaultCapStepPercent           = 2
)

type PowerManagementConfiguration struct {
	DisablePowerAdvisor bool
	DisablePowerCapping bool
	PowerReductionRatio int

	// EnableGPUPowerManagement enables GPU power management on nodes with accelerators. Which one of CPU and
	// GPU power management may run is told by the node: CPU on nodes without accelerators, GPU on the others.
	// DisablePowerAdvisor, DisablePowerCapping and PowerReductionRatio apply to whichever one runs.
	EnableGPUPowerManagement bool
	// CapStepPercent is the percentage of the power above budget GPU power capping cuts in each round
	CapStepPercent int
}

func NewPowerManagementConfiguration() *PowerManagementConfiguration {
	// Safe defaults: advisor and capping are disabled until explicitly enabled.
	// In normal startup these are immediately overridden by CLI options (via ApplyTo),
	// and later updated by KCC dynamic config. They only take effect when Configuration
	// is constructed directly without going through the CLI path (e.g., in unit tests).
	return &PowerManagementConfiguration{
		DisablePowerAdvisor:      DefaultDisablePowerAdvisor,
		PowerReductionRatio:      DefaultPowerReductionRatio,
		DisablePowerCapping:      DefaultDisablePowerCapping,
		EnableGPUPowerManagement: DefaultEnableGPUPowerManagement,
		CapStepPercent:           DefaultCapStepPercent,
	}
}

func (c *PowerManagementConfiguration) ApplyConfiguration(conf *crd.DynamicConfigCRD) {
	if conf == nil || conf.PowerManagementConfiguration == nil {
		return
	}

	pmc := conf.PowerManagementConfiguration
	if disablePowerAdvisor := pmc.Spec.Config.DisablePowerAdvisor; disablePowerAdvisor != nil {
		c.DisablePowerAdvisor = *disablePowerAdvisor
	}
	if powerReductionRatio := pmc.Spec.Config.PowerReductionRatio; powerReductionRatio != nil {
		c.PowerReductionRatio = int(*powerReductionRatio)
	}
	if disablePowerCapping := pmc.Spec.Config.DisablePowerCapping; disablePowerCapping != nil {
		c.DisablePowerCapping = *disablePowerCapping
	}
	if enableGPUPowerManagement := pmc.Spec.Config.EnableGPUPowerManagement; enableGPUPowerManagement != nil {
		c.EnableGPUPowerManagement = *enableGPUPowerManagement
	}
	if capStepPercent := pmc.Spec.Config.CapStepPercent; capStepPercent != nil {
		c.CapStepPercent = int(*capStepPercent)
	}

	if klog.V(6).Enabled() {
		general.Infof("pap: kcc delivered pmc = %v", c)
	}
}
