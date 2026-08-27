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
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/kubewharf/katalyst-core/pkg/config"
	agentconf "github.com/kubewharf/katalyst-core/pkg/config/agent"
	"github.com/kubewharf/katalyst-core/pkg/config/generic"
	"github.com/kubewharf/katalyst-core/pkg/metaserver"
	"github.com/kubewharf/katalyst-core/pkg/metaserver/agent"
	"github.com/kubewharf/katalyst-core/pkg/metaserver/kcc"
	metricspool "github.com/kubewharf/katalyst-core/pkg/metrics/metrics-pool"
)

type fakeNodeFetcher struct {
	node *v1.Node
	err  error
}

func (f *fakeNodeFetcher) Run(_ context.Context) {}

func (f *fakeNodeFetcher) GetNode(_ context.Context) (*v1.Node, error) {
	return f.node, f.err
}

func nodeWithLabels(labels map[string]string) *v1.Node {
	return &v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "node", Labels: labels}}
}

func TestNewGPUPowerAwarePlugin(t *testing.T) {
	t.Parallel()

	gpuNode := nodeWithLabels(map[string]string{"accelerator": "NVIDIA-H20"})
	tests := []struct {
		name        string
		nodeFetcher *fakeNodeFetcher
		labelKey    string
		wantNil     bool
	}{
		{
			name:        "gpu node starts",
			nodeFetcher: &fakeNodeFetcher{node: gpuNode},
			labelKey:    "accelerator",
		},
		{
			name:        "cpu node does not start",
			nodeFetcher: &fakeNodeFetcher{node: nodeWithLabels(map[string]string{"nodeLevel": "ai"})},
			labelKey:    "accelerator",
			wantNil:     true,
		},
		{
			name:        "unknown node is taken as a cpu node",
			nodeFetcher: &fakeNodeFetcher{err: errors.New("kubelet unreachable")},
			labelKey:    "accelerator",
			wantNil:     true,
		},
		{
			name:        "no node has accelerators without the label key",
			nodeFetcher: &fakeNodeFetcher{node: gpuNode},
			wantNil:     true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			conf := &config.Configuration{
				GenericConfiguration: generic.NewGenericConfiguration(),
				AgentConfiguration:   agentconf.NewAgentConfiguration(),
			}
			conf.PowerAwarePluginConfiguration.AcceleratorNodeLabelKey = tt.labelKey
			// unix socket paths are limited in length, too short for t.TempDir on some platforms
			sockDir, err := os.MkdirTemp("", "gpap-")
			require.NoError(t, err)
			t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
			conf.GPUPowerAwarePluginConfiguration.GPUPowerCappingAdvisorSocketAbsPath = filepath.Join(sockDir, "gpu.sock")
			metaServer := &metaserver.MetaServer{
				MetaAgent:            &agent.MetaAgent{NodeFetcher: tt.nodeFetcher},
				ConfigurationManager: &kcc.DummyConfigurationManager{},
			}

			got, err := NewGPUPowerAwarePlugin("gpu_power_aware", conf, nil, metricspool.DummyMetricsEmitterPool{},
				metaServer, nil)
			require.NoError(t, err)
			require.Equal(t, tt.wantNil, got == nil)
		})
	}
}
