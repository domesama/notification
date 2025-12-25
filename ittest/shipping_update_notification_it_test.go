package ittest

import (
	"context"
	"testing"

	"github.com/domesama/notification/ittest/stub"
	"github.com/domesama/notification/notichannel"
	"github.com/domesama/notification/notification"
	"github.com/domesama/notification/utils/testutils"
	"github.com/stretchr/testify/suite"
)

type ShippingUpdateNotificationITTestSuite struct {
	BaseNotificationITTestSuite
	metricHelper testutils.MetricHelper[notification.NotificationMetric]
}

func (t *ShippingUpdateNotificationITTestSuite) SetupSuite() {
	t.BaseNotificationITTestSuite.SetupSuite()
	t.metricHelper = testutils.NewMetricHelper(
		t.T(),
		t.cnt.TelemetryServer,
		t.cnt.ShippingUpdateNotificationService.NotificationMetric,
		notification.NewNotificationMetrics,
	)
}
func TestShippingUpdateNotificationITTestSuite(t *testing.T) {
	suite.Run(t, new(ShippingUpdateNotificationITTestSuite))
}
func (t *ShippingUpdateNotificationITTestSuite) TestShippingUpdateNotification() {
	ctx := context.Background()
	t.metricHelper.ResetMetric()
	// Setup: Generate device tokens for customer (receiver)
	customerID := "customer-1"
	stub.GenerateUserDeviceTokens(ctx, t.cnt.Database, customerID, 3)
	// Create test shipping updates
	updates := []any{
		stub.CreateShippingUpdate("ORD-001", customerID, "shop-1", "TRACK-001", "shipped", "Warehouse A"),
		stub.CreateShippingUpdate("ORD-002", customerID, "shop-2", "TRACK-002", "in_transit", "Distribution Center"),
		stub.CreateShippingUpdate("ORD-003", customerID, "shop-3", "TRACK-003", "delivered", "Customer Address"),
	}

	port := t.cnt.NotificationContainer.HTTPServer.GetRunningPort()
	CallNotificationAPI(t.T(), ctx, port, "/shipping-update", updates...)

	t.AssertShippingUpdateNotificationMetrics()
}
func (t *ShippingUpdateNotificationITTestSuite) AssertShippingUpdateNotificationMetrics() {
	// Assert 3 successful push notifications (via default fallback)
	// Assert 3 fallbacks to default push channel
	// Shipping update has no dedicated channel, so it falls back to default push
	// Total: 6 metric events (3 push notifications + 3 push fallbacks)
	t.metricHelper.EventuallyAssertSelectedCounterMetrics(
		map[string][]testutils.Label{
			notification.SuccessNotificationMetric.GetCounterMetricKey(): {
				{
					LabelName:     "channel",
					LabelValue:    notichannel.PushNotificationChannel.ToString(),
					ExpectedValue: 3,
				},
			},
			notification.FallBackToDefaultMetric.GetCounterMetricKey(): {
				{
					LabelName:     "channel",
					LabelValue:    notichannel.PushNotificationChannel.ToString(),
					ExpectedValue: 3,
				},
			},
		}, 6,
	)
}
