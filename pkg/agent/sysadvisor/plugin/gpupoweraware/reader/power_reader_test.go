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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/kubewharf/katalyst-core/pkg/consts"
	utilmetric "github.com/kubewharf/katalyst-core/pkg/util/metric"
)

type fakeGPUMetricsGetter struct {
	metrics map[string]map[string]utilmetric.MetricData
}

func (f *fakeGPUMetricsGetter) GetGPUMetrics(metricName string) map[string]utilmetric.MetricData {
	return f.metrics[metricName]
}

func Test_metricStorePowerReader_getTotalPower(t *testing.T) {
	t.Parallel()

	now := time.Now()
	fresh := now.Add(-time.Second)
	stale := now.Add(-powerTolerationTime - time.Second)

	tests := []struct {
		name    string
		powers  map[string]utilmetric.MetricData
		want    int
		wantErr bool
	}{
		{
			name: "sums up all gpus",
			powers: map[string]utilmetric.MetricData{
				"GPU-0": {Value: 180.25, Time: &fresh},
				"GPU-1": {Value: 61.5, Time: &fresh},
			},
			want: 241,
		},
		{
			name: "leaves out a gpu no longer reported",
			powers: map[string]utilmetric.MetricData{
				"GPU-0": {Value: 180.25, Time: &fresh},
				"GPU-1": {Value: 61.5, Time: &stale},
				"GPU-2": {Value: 70},
			},
			want: 180,
		},
		{
			name: "no gpu reported lately",
			powers: map[string]utilmetric.MetricData{
				"GPU-0": {Value: 180.25, Time: &stale},
			},
			wantErr: true,
		},
		{
			name:    "no gpu power at all",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := &metricStorePowerReader{
				GPUMetricsGetter: &fakeGPUMetricsGetter{
					metrics: map[string]map[string]utilmetric.MetricData{consts.MetricGPUPowerUsedWatts: tt.powers},
				},
			}

			got, err := m.getTotalPower(now)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_metricStorePowerReader_GetTotalPower(t *testing.T) {
	t.Parallel()

	now := time.Now()
	store := utilmetric.NewMetricStore()
	store.SetGPUMetric("GPU-0", consts.MetricGPUPowerUsedWatts, utilmetric.MetricData{Value: 180.25, Time: &now})
	store.SetGPUMetric("GPU-0", consts.MetricGPUSMClockMHZ, utilmetric.MetricData{Value: 1410, Time: &now})

	powerReader := NewMetricStorePowerReader(store)
	assert.NoError(t, powerReader.Start())

	got, err := powerReader.GetTotalPower(context.TODO())
	assert.NoError(t, err)
	assert.Equal(t, 180, got)
}
