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

type PaymentReminderNotificationITTestSuite struct {
	BaseNotificationITTestSuite
	metricHelper testutils.MetricHelper[notification.NotificationMetric]
}

func (t *PaymentReminderNotificationITTestSuite) SetupSuite() {
	t.BaseNotificationITTestSuite.SetupSuite()

	t.metricHelper = testutils.NewMetricHelper(
		t.T(),
		t.cnt.TelemetryServer,
		t.cnt.PaymentReminderNotificationService.NotificationMetric,
		notification.NewNotificationMetrics,
	)
}
func TestPaymentReminderNotificationITTestSuite(t *testing.T) {
	suite.Run(t, new(PaymentReminderNotificationITTestSuite))
}
func (t *PaymentReminderNotificationITTestSuite) TestPaymentReminderNotification() {
	ctx := context.Background()
	t.metricHelper.ResetMetric()
	// Setup: Generate device tokens for customer (receiver)
	customerID := "customer-1"
	stub.GenerateUserDeviceTokens(ctx, t.cnt.Database, customerID, 3)
	// Create test payment reminders
	reminders := []any{
		stub.CreatePaymentReminder("ORD-001", customerID, "shop-1", 99.99, "USD", 5),
		stub.CreatePaymentReminder("ORD-002", customerID, "shop-2", 149.50, "USD", 10),
		stub.CreatePaymentReminder("ORD-003", customerID, "shop-3", 75.00, "USD", 3),
	}

	port := t.cnt.NotificationContainer.HTTPServer.GetRunningPort()
	CallNotificationAPI(t.T(), ctx, port, "/payment-reminder", reminders...)

	t.AssertPaymentReminderNotificationMetrics()
}
func (t *PaymentReminderNotificationITTestSuite) AssertPaymentReminderNotificationMetrics() {
	// Assert 3 successful push notifications (via default fallback)
	// Assert 3 fallbacks to default push channel
	// Payment reminder has no dedicated channel, so it falls back to default push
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
