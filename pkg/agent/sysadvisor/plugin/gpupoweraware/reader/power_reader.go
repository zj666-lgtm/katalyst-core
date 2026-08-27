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

package reader

import (
	"context"
	"time"

	"github.com/pkg/errors"

	"github.com/kubewharf/katalyst-core/pkg/consts"
	"github.com/kubewharf/katalyst-core/pkg/util/general"
	utilmetric "github.com/kubewharf/katalyst-core/pkg/util/metric"
)

// powerTolerationTime is how old the power usage of a gpu in metric store may be to still count. Metric store takes
// gpu metrics in every few seconds, so anything older tells the gpu is no longer reported.
const powerTolerationTime = 15 * time.Second

type PowerReader interface {
	Start() error
	GetTotalPower(ctx context.Context) (int, error)
}

// GPUMetricsGetter gets the metric of all gpus having it, by gpu uuid.
type GPUMetricsGetter interface {
	GetGPUMetrics(metricName string) map[string]utilmetric.MetricData
}

type metricStorePowerReader struct {
	GPUMetricsGetter
}

func (m *metricStorePowerReader) Start() error {
	return nil
}

func isPowerDataFresh(data utilmetric.MetricData, now time.Time) bool {
	if data.Time == nil {
		return false
	}
	return now.Before(data.Time.Add(powerTolerationTime))
}

func (m *metricStorePowerReader) GetTotalPower(_ context.Context) (int, error) {
	return m.getTotalPower(time.Now())
}

// getTotalPower sums up the power usage of the gpus reported lately; a gpu no longer reported is taken as gone.
func (m *metricStorePowerReader) getTotalPower(now time.Time) (int, error) {
	gpuPowers := m.GetGPUMetrics(consts.MetricGPUPowerUsedWatts)

	total, freshCount := float64(0), 0
	for _, data := range gpuPowers {
		if !isPowerDataFresh(data, now) {
			continue
		}
		total += data.Value
		freshCount++
	}

	if freshCount == 0 {
		return 0, errors.New("no fresh gpu power usage in metric store")
	}
	if freshCount < len(gpuPowers) {
		general.InfofV(6, "pap-gpu: only %d of %d gpus in metric store have fresh power usage", freshCount, len(gpuPowers))
	}
	return int(total), nil
}

// NewMetricStorePowerReader creates a reader of the gpu power usage kept in metric store.
func NewMetricStorePowerReader(gpuMetricsGetter GPUMetricsGetter) PowerReader {
	return &metricStorePowerReader{
		GPUMetricsGetter: gpuMetricsGetter,
	}
}
