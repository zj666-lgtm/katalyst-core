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

// Package nodetype tells the kind of node that power management runs on.
package nodetype

import (
	"context"

	"github.com/pkg/errors"

	"github.com/kubewharf/katalyst-core/pkg/metaserver/agent/node"
)

// IsAcceleratorNode tells whether the node has accelerators, such as gpu, npu or xpu, by the label having a value,
// which is returned as well, e.g. accelerator=NVIDIA-H20. An empty label key takes every node as one without them.
func IsAcceleratorNode(ctx context.Context, nodeFetcher node.NodeFetcher, labelKey string) (bool, string, error) {
	if len(labelKey) == 0 {
		return false, "", nil
	}
	if nodeFetcher == nil {
		return false, "", errors.New("no node fetcher")
	}

	nodeObj, err := nodeFetcher.GetNode(ctx)
	if err != nil {
		return false, "", errors.Wrap(err, "failed to get node")
	}
	if nodeObj == nil {
		return false, "", errors.New("got nil node")
	}

	accelerator := nodeObj.Labels[labelKey]
	return len(accelerator) > 0, accelerator, nil
}
