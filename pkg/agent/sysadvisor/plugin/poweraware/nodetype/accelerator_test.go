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

package nodetype

import (
	"context"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/kubewharf/katalyst-core/pkg/metaserver/agent/node"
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

func TestIsAcceleratorNode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		nodeFetcher     node.NodeFetcher
		labelKey        string
		want            bool
		wantAccelerator string
		wantErr         bool
	}{
		{
			name:            "nvidia gpu",
			nodeFetcher:     &fakeNodeFetcher{node: nodeWithLabels(map[string]string{"accelerator": "NVIDIA-H20"})},
			labelKey:        "accelerator",
			want:            true,
			wantAccelerator: "NVIDIA-H20",
		},
		{
			name:            "npu counts as well",
			nodeFetcher:     &fakeNodeFetcher{node: nodeWithLabels(map[string]string{"accelerator": "Ascend910B2"})},
			labelKey:        "accelerator",
			want:            true,
			wantAccelerator: "Ascend910B2",
		},
		{
			name:        "label with empty value",
			nodeFetcher: &fakeNodeFetcher{node: nodeWithLabels(map[string]string{"accelerator": ""})},
			labelKey:    "accelerator",
		},
		{
			name:        "label missing",
			nodeFetcher: &fakeNodeFetcher{node: nodeWithLabels(map[string]string{"nodeLevel": "ai"})},
			labelKey:    "accelerator",
		},
		{
			name:        "empty label key reads no node",
			nodeFetcher: &fakeNodeFetcher{err: errors.New("must not be called")},
		},
		{
			name:        "node unavailable",
			nodeFetcher: &fakeNodeFetcher{err: errors.New("kubelet unreachable")},
			labelKey:    "accelerator",
			wantErr:     true,
		},
		{
			name:        "nil node",
			nodeFetcher: &fakeNodeFetcher{},
			labelKey:    "accelerator",
			wantErr:     true,
		},
		{
			name:     "nil node fetcher",
			labelKey: "accelerator",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, accelerator, err := IsAcceleratorNode(context.TODO(), tt.nodeFetcher, tt.labelKey)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.wantAccelerator, accelerator)
		})
	}
}
