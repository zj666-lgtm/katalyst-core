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

package poweraware

import (
	"testing"

	"github.com/stretchr/testify/require"
	cliflag "k8s.io/component-base/cli/flag"

	powerconf "github.com/kubewharf/katalyst-core/pkg/config/agent/sysadvisor/poweraware"
)

func TestPowerAwarePluginOptions_AcceleratorNodeLabelKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "default accelerator label", want: powerconf.DefaultAcceleratorNodeLabelKey},
		{name: "custom label", args: []string{"--power-aware-accelerator-node-label-key=nvidia.com/gpu.present"}, want: "nvidia.com/gpu.present"},
		{name: "empty runs on every node", args: []string{"--power-aware-accelerator-node-label-key="}, want: ""},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			options := NewPowerAwarePluginOptions()
			conf := powerconf.NewPowerAwarePluginConfiguration()
			require.Equal(t, powerconf.DefaultAcceleratorNodeLabelKey, conf.AcceleratorNodeLabelKey)

			fss := &cliflag.NamedFlagSets{}
			options.AddFlags(fss)
			fs := fss.FlagSet("power-aware-plugin")
			require.Equal(t, "accelerator", fs.Lookup("power-aware-accelerator-node-label-key").DefValue)
			require.NoError(t, fs.Parse(tt.args))

			conf.AcceleratorNodeLabelKey = "stale"
			require.NoError(t, options.ApplyTo(conf))
			require.Equal(t, tt.want, conf.AcceleratorNodeLabelKey)
		})
	}
}
