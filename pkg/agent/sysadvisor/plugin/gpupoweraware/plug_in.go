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

	"github.com/pkg/errors"

	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/metacache"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/gpupoweraware/advisor"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/gpupoweraware/capper/server"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/gpupoweraware/reader"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/poweraware/nodetype"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin/poweraware/spec"
	"github.com/kubewharf/katalyst-core/pkg/config"
	"github.com/kubewharf/katalyst-core/pkg/config/agent/dynamic/crd"
	"github.com/kubewharf/katalyst-core/pkg/metaserver"
	"github.com/kubewharf/katalyst-core/pkg/metrics"
	metricspool "github.com/kubewharf/katalyst-core/pkg/metrics/metrics-pool"
	"github.com/kubewharf/katalyst-core/pkg/util/general"
)

const metricName = "gpu-poweraware-advisor-plugin"

type gpuPowerPlugin struct {
	name string

	emitter metrics.MetricEmitter
	advisor advisor.Advisor
}

func (g gpuPowerPlugin) Name() string {
	return g.name
}

func (g gpuPowerPlugin) Init() error {
	return g.advisor.Init()
}

func (g gpuPowerPlugin) Run(ctx context.Context) {
	general.Infof("pap-gpu: gpuPowerPlugin.Run() calling advisor.Run()...")
	g.advisor.Run(ctx)
}

func NewGPUPowerAwarePlugin(
	pluginName string,
	conf *config.Configuration,
	_ interface{},
	emitterPool metricspool.MetricsEmitterPool,
	metaServer *metaserver.MetaServer,
	_ metacache.MetaCache,
) (plugin.SysAdvisorPlugin, error) {
	// gpu power management runs only on nodes with accelerators, where cpu power management stays off;
	// a node that can not be told is taken as a cpu node, as cpu power management does, so that only
	// one of them ever runs on a node
	isAcceleratorNode, accelerator, err := nodetype.IsAcceleratorNode(context.Background(), metaServer.NodeFetcher,
		conf.PowerAwarePluginConfiguration.AcceleratorNodeLabelKey)
	if err != nil {
		general.Warningf("pap-gpu: failed to tell whether node has accelerators, not to start: %v", err)
		return nil, nil
	}
	if !isAcceleratorNode {
		general.Infof("pap-gpu: node has no accelerator, not to start gpu power aware plugin")
		return nil, nil
	}
	general.Infof("pap-gpu: node has accelerator %s", accelerator)

	general.Infof("pap-gpu: NewGPUPowerAwarePlugin called, pluginName=%s", pluginName)
	general.Infof("pap-gpu: socket path config: %s", conf.GPUPowerAwarePluginConfiguration.GPUPowerCappingAdvisorSocketAbsPath)

	emitter := emitterPool.GetDefaultMetricsEmitter().WithTags(metricName)

	specPrefix := conf.PowerAwarePluginConfiguration.AnnotationKeyPrefix
	nodeFetcher := metaServer.NodeFetcher
	specFetcher := spec.NewFetcher(nodeFetcher, specPrefix)

	general.Infof("pap-gpu: powerCapper service: creating powerCapper via server.NewCapper...")
	powerCapper, err := server.NewCapper(conf, emitter)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create advisor")
	}
	general.Infof("pap-gpu: powerCapper service: powerCapper server created")

	// shares the power management configuration with the cpu power aware plugin; watching it twice is fine
	if err := metaServer.ConfigurationManager.AddConfigWatcher(crd.PowerManagementConfigurationGVR); err != nil {
		return nil, errors.Wrap(err, "pap-gpu: failed to watch for power management configuration")
	}

	// gpu power usage comes from metric store, where it takes an external metric source to put it
	powerReader := reader.NewMetricStorePowerReader(metaServer)
	gpuAdvisor, err := advisor.New(conf.PowerAwarePluginConfiguration.DryRun, conf.DynamicAgentConfiguration,
		specFetcher, powerReader, powerCapper)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create gpu advisor")
	}
	general.Infof("pap-gpu: advisor: advisor created")

	advisorPlugin, err := newPluginWithAdvisor(pluginName, emitter, gpuAdvisor)
	if err != nil {
		general.Errorf("pap-gpu: advisorPlugin: newPluginWithAdvisor failed: %v", err)
		return nil, err
	}
	general.Infof("pap-gpu: advisorPlugin: NewGPUPowerAwarePlugin done, advisorPlugin=%v", advisorPlugin)
	return advisorPlugin, nil
}

func newPluginWithAdvisor(pluginName string, emitter metrics.MetricEmitter, advisor advisor.Advisor,
) (plugin.SysAdvisorPlugin, error) {
	return &gpuPowerPlugin{
		name:    pluginName,
		emitter: emitter,
		advisor: advisor,
	}, nil
}
