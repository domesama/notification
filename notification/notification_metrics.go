package notification

import (
	"context"
	"fmt"
	"strings"

	doakesmetrics "github.com/domesama/doakes/metrics"
	"github.com/domesama/notification/notichannel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type (
	NotificationMetric struct {
		Name                          string
		SuccessNotiCounter            metric.Int64Counter
		FailedNotiCounter             metric.Int64Counter
		DefaultChannelFallbackCounter metric.Int64Counter
		NoDefaultChannelCounter       metric.Int64Counter
	}

	NotificationMetricType string
)

const (
	SuccessNotificationMetric NotificationMetricType = "noti_success"
	FailedNotificationMetric  NotificationMetricType = "noti_failed"
	FallBackToDefaultMetric   NotificationMetricType = "fallback_to_default"
	NoDefaultFoundMetric      NotificationMetricType = "noti_no_default_found"
)

func NewNotificationMetrics(name string) *NotificationMetric {
	name = strings.ToLower(name)
	successCounter, err := doakesmetrics.GetDefaultMeter().Int64Counter(SuccessNotificationMetric.GetMetricName(name))
	if err != nil {
		panic(err)
	}
	failedCounter, err := doakesmetrics.GetDefaultMeter().Int64Counter(FailedNotificationMetric.GetMetricName(name))
	if err != nil {
		panic(err)
	}
	defaultChannelFallbackCounter, err := doakesmetrics.GetDefaultMeter().Int64Counter(FallBackToDefaultMetric.GetMetricName(name))
	if err != nil {
		panic(err)
	}
	noDefaultChannelCounter, err := doakesmetrics.GetDefaultMeter().Int64Counter(NoDefaultFoundMetric.GetMetricName(name))
	if err != nil {
		panic(err)
	}
	return &NotificationMetric{
		Name:                          name,
		SuccessNotiCounter:            successCounter,
		FailedNotiCounter:             failedCounter,
		DefaultChannelFallbackCounter: defaultChannelFallbackCounter,
		NoDefaultChannelCounter:       noDefaultChannelCounter,
	}
}

func (m *NotificationMetric) IncrementSuccess(ctx context.Context, channelType notichannel.ChannelType) {
	m.SuccessNotiCounter.Add(ctx, 1, metric.WithAttributes(attribute.String("channel", string(channelType))))
}

func (m *NotificationMetric) IncrementFailed(ctx context.Context, channelType notichannel.ChannelType) {
	m.FailedNotiCounter.Add(ctx, 1, metric.WithAttributes(attribute.String("channel", string(channelType))))
}

func (m *NotificationMetric) IncrementDefaultChannelFallbackCounter(ctx context.Context,
	channelType notichannel.ChannelType) {
	m.DefaultChannelFallbackCounter.Add(ctx, 1, metric.WithAttributes(attribute.String("channel", string(channelType))))
}

func (m *NotificationMetric) IncrementNoDefaultFound(ctx context.Context) {
	m.NoDefaultChannelCounter.Add(ctx, 1)
}

func (n NotificationMetricType) GetMetricName(name string) string {
	return fmt.Sprintf("%v_%v", name, string(n))
}

func (n NotificationMetricType) GetCounterMetricKey() string {
	return fmt.Sprintf("%v_total", string(n))
}
