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

type PurchaseNotificationITTestSuite struct {
	BaseNotificationITTestSuite
	metricHelper testutils.MetricHelper[notification.NotificationMetric]
}

func (t *PurchaseNotificationITTestSuite) SetupSuite() {
	t.BaseNotificationITTestSuite.SetupSuite()

	t.metricHelper = testutils.NewMetricHelper(
		t.T(),
		t.cnt.TelemetryServer,
		t.cnt.PurchaseNotificationService.NotificationMetric,
		notification.NewNotificationMetrics,
	)
}

func TestPurchaseNotificationITTestSuite(t *testing.T) {
	suite.Run(t, new(PurchaseNotificationITTestSuite))
}

func (t *PurchaseNotificationITTestSuite) TestPurchaseNotification() {
	ctx := context.Background()

	t.metricHelper.ResetMetric()

	// Setup: Generate device tokens and email info for shop owner (receiver)
	shopOwnerID := "shop-owner-1"
	stub.GenerateUserDeviceTokens(ctx, t.cnt.Database, shopOwnerID, 3)
	stub.GenerateUserEmailInfo(ctx, t.cnt.Database, shopOwnerID)

	// Create test purchase updates
	purchases := []any{
		stub.CreatePurchaseUpdate("ORD-001", "buyer-1", shopOwnerID, "Product A", 99.99, "USD", "pending"),
		stub.CreatePurchaseUpdate("ORD-002", "buyer-2", shopOwnerID, "Product B", 149.50, "USD", "confirmed"),
		stub.CreatePurchaseUpdate("ORD-003", "buyer-3", shopOwnerID, "Product C", 75.00, "USD", "pending"),
	}

	port := t.cnt.NotificationContainer.HTTPServer.GetRunningPort()
	CallNotificationAPI(t.T(), ctx, port, "/purchase", purchases...)

	t.AssertPurchaseNotificationMetrics()
	t.AssertEmailNotificationSent(ctx, shopOwnerID, len(purchases))
}

func (t *PurchaseNotificationITTestSuite) AssertPurchaseNotificationMetrics() {
	// Assert 3 successful email notifications (dedicated purchase email invoker)
	// Assert 3 successful push notifications (dedicated purchase push invoker)
	// No fallback metrics expected since purchase has dedicated channels
	// Total: 6 metric events (3 emails + 3 push notifications)
	t.metricHelper.EventuallyAssertSelectedCounterMetrics(
		map[string][]testutils.Label{
			notification.SuccessNotificationMetric.GetCounterMetricKey(): {
				{
					LabelName:     "channel",
					LabelValue:    notichannel.EmailChannel.ToString(),
					ExpectedValue: 3,
				},
				{
					LabelName:     "channel",
					LabelValue:    notichannel.PushNotificationChannel.ToString(),
					ExpectedValue: 3,
				},
			},
		}, 6,
	)
}
