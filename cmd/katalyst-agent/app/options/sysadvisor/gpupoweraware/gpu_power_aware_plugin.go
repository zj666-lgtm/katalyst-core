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

package gpupoweraware

import (
	cliflag "k8s.io/component-base/cli/flag"

	"github.com/kubewharf/katalyst-core/pkg/config/agent/sysadvisor/gpupoweraware"
)

type PowerAwarePluginOptions struct {
	GPUPowerCappingAdvisorSocketAbsPath string
}

func (p *PowerAwarePluginOptions) AddFlags(fss *cliflag.NamedFlagSets) {
	fs := fss.FlagSet("gpu-power-aware-plugin")
	fs.StringVar(&p.GPUPowerCappingAdvisorSocketAbsPath,
		"gpu-power-capping-advisor-sock-abs-path",
		p.GPUPowerCappingAdvisorSocketAbsPath,
		"absolute path of unix socket file for gpu power capping advisor served in sys-advisor")
}

func (p *PowerAwarePluginOptions) ApplyTo(o *gpupoweraware.GPUPowerAwarePluginConfiguration) error {
	o.GPUPowerCappingAdvisorSocketAbsPath = p.GPUPowerCappingAdvisorSocketAbsPath
	return nil
}

func NewPowerAwarePluginOptions() *PowerAwarePluginOptions {
	return &PowerAwarePluginOptions{
		GPUPowerCappingAdvisorSocketAbsPath: "/root/tce/sysadvisor/sys-advisor/node_gpu_power_cap.sock",
	}
}
