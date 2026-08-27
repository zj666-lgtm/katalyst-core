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

package sysadvisor

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kubewharf/katalyst-core/cmd/katalyst-agent/app/options"
	"github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/metacache"
	pkgplugin "github.com/kubewharf/katalyst-core/pkg/agent/sysadvisor/plugin"
	"github.com/kubewharf/katalyst-core/pkg/config"
	"github.com/kubewharf/katalyst-core/pkg/metaserver"
	"github.com/kubewharf/katalyst-core/pkg/metaserver/agent"
	"github.com/kubewharf/katalyst-core/pkg/metaserver/agent/metric"
	"github.com/kubewharf/katalyst-core/pkg/metrics"
	metricspool "github.com/kubewharf/katalyst-core/pkg/metrics/metrics-pool"
)

func TestAdvisorAgent_getAdvisorPlugins_skipsNilPlugin(t *testing.T) {
	t.Parallel()

	conf, err := options.NewOptions().Config()
	require.NoError(t, err)
	conf.SysAdvisorPlugins = []string{"skipped", "kept"}
	conf.GenericSysAdvisorConfiguration.StateFileDirectory = t.TempDir()

	m := &AdvisorAgent{
		config:   conf,
		emitPool: metricspool.DummyMetricsEmitterPool{},
		metaServer: &metaserver.MetaServer{MetaAgent: &agent.MetaAgent{
			MetricsFetcher: metric.NewFakeMetricsFetcher(metrics.DummyMetrics{}),
		}},
	}

	err = m.getAdvisorPlugins(map[string]pkgplugin.AdvisorPluginInitFunc{
		"skipped": func(string, *config.Configuration, interface{}, metricspool.MetricsEmitterPool,
			*metaserver.MetaServer, metacache.MetaCache,
		) (pkgplugin.SysAdvisorPlugin, error) {
			return nil, nil
		},
		"kept": func(string, *config.Configuration, interface{}, metricspool.MetricsEmitterPool,
			*metaserver.MetaServer, metacache.MetaCache,
		) (pkgplugin.SysAdvisorPlugin, error) {
			return pkgplugin.DummySysAdvisorPlugin{}, nil
		},
	})
	require.NoError(t, err)
	require.Len(t, m.plugins, 1)

	// the skipped plugin is never initialized nor run
	m.init()
	require.Len(t, m.pluginsToRun, 1)
}
