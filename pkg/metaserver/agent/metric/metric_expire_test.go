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

package metric

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	utilmetric "github.com/kubewharf/katalyst-core/pkg/util/metric"
)

func TestMetricExpire(t *testing.T) {
	t.Parallel()

	updateTime := time.Now().Add(-65 * time.Second)
	metricData := utilmetric.MetricData{
		Time: &updateTime,
	}
	checkMetricDataExpire := checkMetricDataExpireFunc(time.Duration(0))
	_, err := checkMetricDataExpire(metricData, nil)
	assert.NoError(t, err)

	checkMetricDataExpire = checkMetricDataExpireFunc(64 * time.Second)
	_, err = checkMetricDataExpire(metricData, nil)
	assert.Equal(t, errMetricDataExpired, err)

	checkMetricDataExpire = checkMetricDataExpireFunc(66 * time.Second)
	_, err = checkMetricDataExpire(metricData, nil)
	assert.NoError(t, err)

	expectErr := errors.New("test")
	_, err = checkMetricDataExpire(metricData, expectErr)
	assert.Equal(t, expectErr, err)

	unixTime := time.Unix(0, 0)
	metricData.Time = &unixTime
	checkMetricDataExpire = checkMetricDataExpireFunc(66 * time.Second)
	_, err = checkMetricDataExpire(metricData, nil)
	assert.NoError(t, err)

	emptyTime := time.Time{}
	metricData.Time = &emptyTime
	checkMetricDataExpire = checkMetricDataExpireFunc(66 * time.Second)
	_, err = checkMetricDataExpire(metricData, nil)
	assert.NoError(t, err)

	metricData.Time = nil
	checkMetricDataExpire = checkMetricDataExpireFunc(66 * time.Second)
	_, err = checkMetricDataExpire(metricData, nil)
	assert.NoError(t, err)
}

func TestGPUMetricExpire(t *testing.T) {
	t.Parallel()

	now := time.Now()
	expired := now.Add(-minimumMetricInsurancePeriod - time.Second)
	store := utilmetric.NewMetricStore()
	store.SetGPUMetric("GPU-0", "test-gpu-metric", utilmetric.MetricData{Value: 1, Time: &now})
	store.SetGPUMetric("GPU-1", "test-gpu-metric", utilmetric.MetricData{Value: 2, Time: &expired})

	fetchers := map[string]interface {
		GetGPUMetric(gpuUUID string, metricName string) (utilmetric.MetricData, error)
		GetGPUMetrics(metricName string) map[string]utilmetric.MetricData
	}{
		"fetcher": &MetricsFetcherImpl{
			metricStore:           store,
			checkMetricDataExpire: checkMetricDataExpireFunc(minimumMetricInsurancePeriod),
		},
		"fake fetcher": &FakeMetricsFetcher{
			metricStore:           store,
			checkMetricDataExpire: checkMetricDataExpireFunc(minimumMetricInsurancePeriod),
		},
	}
	for name, fetcher := range fetchers {
		data, err := fetcher.GetGPUMetric("GPU-0", "test-gpu-metric")
		assert.NoError(t, err, name)
		assert.Equal(t, float64(1), data.Value, name)

		_, err = fetcher.GetGPUMetric("GPU-1", "test-gpu-metric")
		assert.True(t, IsMetricDataExpired(err), name)
		_, err = fetcher.GetGPUMetric("GPU-2", "test-gpu-metric")
		assert.Error(t, err, name)

		// a gpu with the metric expired is left out
		assert.Equal(t, map[string]utilmetric.MetricData{"GPU-0": {Value: 1, Time: &now}},
			fetcher.GetGPUMetrics("test-gpu-metric"), name)
	}

	fakeFetcher := NewFakeMetricsFetcher(nil).(*FakeMetricsFetcher)
	fakeFetcher.SetGPUMetric("GPU-0", "test-gpu-metric", utilmetric.MetricData{Value: 3, Time: &now})
	data, err := fakeFetcher.GetGPUMetric("GPU-0", "test-gpu-metric")
	assert.NoError(t, err)
	assert.Equal(t, float64(3), data.Value)
}
