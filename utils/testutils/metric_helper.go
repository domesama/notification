package testutils

import (
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/domesama/doakes/server"
	doakestest "github.com/domesama/doakes/testutil"
	"github.com/stretchr/testify/assert"
)

type MetricHelper[T any] struct {
	t                *testing.T
	mu               sync.RWMutex
	internalPrefix   string
	metric           *T
	metricInitFn     func(prefix string) *T
	PrometheusHelper *doakestest.PrometheusHelper
}

func NewMetricHelper[T any](
	t *testing.T,
	telemetryServer *server.TelemetryServer,
	initializedMetric *T,
	metricInitFn func(prefix string) *T) MetricHelper[T] {
	return MetricHelper[T]{
		t:                t,
		metric:           initializedMetric,
		metricInitFn:     metricInitFn,
		PrometheusHelper: doakestest.NewPrometheusHelper(telemetryServer.GetRunningPort()),
	}
}

type Label struct {
	LabelName     string
	LabelValue    string
	ExpectedValue int
}

type metricAssertion map[string][]Label

func (m *MetricHelper[T]) EventuallyAssertSelectedCounterMetrics(
	metricToAssert map[string][]Label,
	expectedTotalMetricCount int,
) {
	assert.Eventually(
		m.t, func() bool {
			actualTotalMetricsCount := m.ReadAndAssertIncomingCounterMetrics(metricToAssert, false)
			if actualTotalMetricsCount == expectedTotalMetricCount {
				m.ReadAndAssertIncomingCounterMetrics(metricToAssert, true)
				return true
			}
			return false
		}, time.Second*5, time.Millisecond*100, "metrics do not match expected within 20 seconds",
	)
}

func (m *MetricHelper[T]) ReadAndAssertIncomingCounterMetrics(
	incoming metricAssertion,
	shouldAssert bool,
) (totalMetricCount int) {
	m.mu.RLock()
	prefix := m.internalPrefix
	m.mu.RUnlock()

	for metricToAssert, properties := range incoming {
		for _, property := range properties {

			var metricLabelToAssert map[string]string
			if property.LabelName != "" {
				metricLabelToAssert = make(map[string]string)
				metricLabelToAssert[property.LabelName] = property.LabelValue
			}

			actualMetric := m.PrometheusHelper.ParseMetrics(m.t).GetSingle(
				m.t, prefix+"_"+metricToAssert,
				metricLabelToAssert,
			)

			if actualMetric == nil {
				continue
			}

			actualValue := int(actualMetric.GetCounter().GetValue())
			if shouldAssert {
				AssertEqualWithMessage(
					m.t,
					fmt.Sprintf(
						"metric of %v_%v_%v_%v",
						m.internalPrefix, metricToAssert, property.LabelName, property.LabelValue,
					),
					property.ExpectedValue,
					actualValue,
				)
				continue
			}

			totalMetricCount += actualValue

		}
	}
	return
}

func (m *MetricHelper[T]) ResetMetric() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.internalPrefix = fmt.Sprintf("test_%d_%d", time.Now().UnixNano(), os.Getpid())
	*m.metric = *m.metricInitFn(m.internalPrefix)
}
