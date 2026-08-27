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
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kubewharf/katalyst-api/pkg/apis/config/v1alpha1"

	"github.com/kubewharf/katalyst-core/pkg/config/agent/dynamic/crd"
)

func boolPtr(value bool) *bool {
	return &value
}

func int32Ptr(value int32) *int32 {
	return &value
}

func TestPowerManagementConfiguration_ApplyConfiguration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		conf *crd.DynamicConfigCRD
		want *PowerManagementConfiguration
	}{
		{
			name: "nil conf",
			conf: nil,
			want: &PowerManagementConfiguration{
				DisablePowerAdvisor: DefaultDisablePowerAdvisor,
				DisablePowerCapping: DefaultDisablePowerCapping,
				PowerReductionRatio: DefaultPowerReductionRatio,
				CapStepPercent:      DefaultCapStepPercent,
			},
		},
		{
			name: "empty conf keeps defaults",
			conf: &crd.DynamicConfigCRD{},
			want: &PowerManagementConfiguration{
				DisablePowerAdvisor: DefaultDisablePowerAdvisor,
				DisablePowerCapping: DefaultDisablePowerCapping,
				PowerReductionRatio: DefaultPowerReductionRatio,
				CapStepPercent:      DefaultCapStepPercent,
			},
		},
		{
			name: "all fields set",
			conf: &crd.DynamicConfigCRD{
				PowerManagementConfiguration: &v1alpha1.PowerManagementConfiguration{
					Spec: v1alpha1.PowerManagementConfigurationSpec{
						Config: v1alpha1.PowerManagementConfig{
							DisablePowerAdvisor: boolPtr(false),
							DisablePowerCapping: boolPtr(false),
							PowerReductionRatio: int32Ptr(50),
							CapStepPercent:      int32Ptr(10),
						},
					},
				},
			},
			want: &PowerManagementConfiguration{
				DisablePowerAdvisor: false,
				DisablePowerCapping: false,
				PowerReductionRatio: 50,
				CapStepPercent:      10,
			},
		},
		{
			name: "partial fields set",
			conf: &crd.DynamicConfigCRD{
				PowerManagementConfiguration: &v1alpha1.PowerManagementConfiguration{
					Spec: v1alpha1.PowerManagementConfigurationSpec{
						Config: v1alpha1.PowerManagementConfig{
							DisablePowerAdvisor: boolPtr(false),
						},
					},
				},
			},
			want: &PowerManagementConfiguration{
				DisablePowerAdvisor: false,
				DisablePowerCapping: DefaultDisablePowerCapping,
				PowerReductionRatio: DefaultPowerReductionRatio,
				CapStepPercent:      DefaultCapStepPercent,
			},
		},
		{
			name: "gpu power management enabled",
			conf: &crd.DynamicConfigCRD{
				PowerManagementConfiguration: &v1alpha1.PowerManagementConfiguration{
					Spec: v1alpha1.PowerManagementConfigurationSpec{
						Config: v1alpha1.PowerManagementConfig{
							DisablePowerAdvisor:      boolPtr(false),
							EnableGPUPowerManagement: boolPtr(true),
							CapStepPercent:           int32Ptr(5),
						},
					},
				},
			},
			want: &PowerManagementConfiguration{
				DisablePowerAdvisor:      false,
				DisablePowerCapping:      DefaultDisablePowerCapping,
				PowerReductionRatio:      DefaultPowerReductionRatio,
				EnableGPUPowerManagement: true,
				CapStepPercent:           5,
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := NewPowerManagementConfiguration()
			c.ApplyConfiguration(tt.conf)

			assert.Equal(t, tt.want.DisablePowerAdvisor, c.DisablePowerAdvisor)
			assert.Equal(t, tt.want.DisablePowerCapping, c.DisablePowerCapping)
			assert.Equal(t, tt.want.PowerReductionRatio, c.PowerReductionRatio)
			assert.Equal(t, tt.want.EnableGPUPowerManagement, c.EnableGPUPowerManagement)
			assert.Equal(t, tt.want.CapStepPercent, c.CapStepPercent)
		})
	}
}

func TestNewPowerManagementConfiguration(t *testing.T) {
	t.Parallel()
	c := NewPowerManagementConfiguration()
	assert.Equal(t, DefaultDisablePowerAdvisor, c.DisablePowerAdvisor)
	assert.Equal(t, DefaultDisablePowerCapping, c.DisablePowerCapping)
	assert.Equal(t, DefaultPowerReductionRatio, c.PowerReductionRatio)
	assert.Equal(t, DefaultEnableGPUPowerManagement, c.EnableGPUPowerManagement)
	assert.Equal(t, DefaultCapStepPercent, c.CapStepPercent)
}
