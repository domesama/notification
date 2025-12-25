package ittest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/domesama/notification/ittest/stub"
	"github.com/domesama/notification/model"
	"github.com/domesama/notification/notichannel"
	"github.com/domesama/notification/notification"
	"github.com/domesama/notification/outgoinghttp"
	"github.com/domesama/notification/utils/testutils"
	"github.com/stretchr/testify/suite"
)

type NotificationErrorITTestSuite struct {
	BasePredicateNotificationITTestSuite
	metricHelper testutils.MetricHelper[notification.NotificationMetric]
}

func (t *NotificationErrorITTestSuite) SetupSuite() {
	// Configure payment reminder to use both email and push channels for partial failure test
	t.NoError(os.Setenv("PAYMENT_REMINDER_NOTIFICATION_CHANNELS", "email,push"))

	t.BasePredicateNotificationITTestSuite.SetupSuite()

	t.metricHelper = testutils.NewMetricHelper(
		t.T(),
		t.cnt.TelemetryServer,
		t.cnt.PaymentReminderNotificationService.NotificationMetric,
		notification.NewNotificationMetrics,
	)
}

func (t *NotificationErrorITTestSuite) TearDownSuite() {
	// Reset the environment variable to avoid affecting other tests
	t.NoError(os.Setenv("PAYMENT_REMINDER_NOTIFICATION_CHANNELS", "push"))
	t.BasePredicateNotificationITTestSuite.TearDownSuite()
}

func TestNotificationErrorITTestSuite(t *testing.T) {
	suite.Run(t, new(NotificationErrorITTestSuite))
}

func (t *NotificationErrorITTestSuite) TestPartialFailNotificationSent() {
	ctx := context.Background()

	t.metricHelper.ResetMetric()

	// Setup stub to cause push notification failure for specific payment reminder
	t.stubDefaultNotiChannel.AddPushNotificationStub(
		stub.NotificationStub{
			Predicates: stub.NewPredicates(stub.WithContainsBody("Payment of 150.00 USD")),
			StubError:  errors.New("simulated push notification failure"),
		},
	)

	// Setup: Generate device tokens and email info for customer (receiver)
	customerID := "customer-1"
	stub.GenerateUserDeviceTokens(ctx, t.cnt.Database, customerID, 3)
	stub.GenerateUserEmailInfo(ctx, t.cnt.Database, customerID)

	// Create payment reminder that will trigger the error
	paymentReminder := stub.CreatePaymentReminder("ORD-001", customerID, "shop-1", 150.00, "USD", 5)

	resp, statusCode := callPaymentReminderNotification[map[string][]notichannel.ChannelError](t, ctx, paymentReminder)
	t.Equal(http.StatusPartialContent, statusCode)
	t.Equal(
		map[string][]notichannel.ChannelError{"failed_channels": {{Channel: notichannel.PushNotificationChannel}}},
		resp,
	)
	t.assertPartialChannelFailMetrics()
}

func (t *NotificationErrorITTestSuite) TestAllChannelsFailed() {
	ctx := context.Background()

	t.metricHelper.ResetMetric()

	// Setup stubs to cause both email and push notification failures
	t.stubDefaultNotiChannel.AddPushNotificationStub(
		stub.NotificationStub{
			Predicates: stub.NewPredicates(stub.WithContainsBody("Payment of 200.00 USD")),
			StubError:  errors.New("simulated push notification failure"),
		},
	)
	t.stubDefaultNotiChannel.AddEmailStub(
		stub.NotificationStub{
			Predicates: stub.NewPredicates(stub.WithContainsBody("Payment of 200.00 USD")),
			StubError:  errors.New("simulated email notification failure"),
		},
	)

	// Setup: Generate device tokens and email info for customer (receiver)
	customerID := "customer-2"
	stub.GenerateUserDeviceTokens(ctx, t.cnt.Database, customerID, 3)
	stub.GenerateUserEmailInfo(ctx, t.cnt.Database, customerID)

	// Create payment reminder that will trigger errors in all channels
	paymentReminder := stub.CreatePaymentReminder("ORD-002", customerID, "shop-2", 200.00, "USD", 3)

	_, statusCode := callPaymentReminderNotification[any](t, ctx, paymentReminder)
	t.Equal(http.StatusInternalServerError, statusCode)
	t.assertAllChannelsFailMetrics()
}

func (t *NotificationErrorITTestSuite) assertPartialChannelFailMetrics() {
	// Assert 1 successful email notification (fallback succeeded)
	// Assert 1 failed push notification (stubbed to fail)
	// Assert 2 fallbacks: 1 email fallback (succeeded) + 1 push fallback (failed)
	// Both channels fall back since payment reminder has no dedicated channels
	// Total: 4 metric events (1 email success + 1 push failure + 2 fallbacks)
	t.metricHelper.EventuallyAssertSelectedCounterMetrics(
		map[string][]testutils.Label{
			notification.SuccessNotificationMetric.GetCounterMetricKey(): {
				{
					LabelName:     "channel",
					LabelValue:    notichannel.EmailChannel.ToString(),
					ExpectedValue: 1,
				},
			},
			notification.FailedNotificationMetric.GetCounterMetricKey(): {
				{
					LabelName:     "channel",
					LabelValue:    notichannel.PushNotificationChannel.ToString(),
					ExpectedValue: 1,
				},
			},
			notification.FallBackToDefaultMetric.GetCounterMetricKey(): {
				{
					LabelName:     "channel",
					LabelValue:    notichannel.EmailChannel.ToString(),
					ExpectedValue: 1,
				},
				{
					LabelName:     "channel",
					LabelValue:    notichannel.PushNotificationChannel.ToString(),
					ExpectedValue: 1,
				},
			},
		}, 4,
	)
}

func (t *NotificationErrorITTestSuite) assertAllChannelsFailMetrics() {
	// Assert 1 failed email notification (stubbed to fail)
	// Assert 1 failed push notification (stubbed to fail)
	// Assert 2 fallbacks: 1 email fallback (failed) + 1 push fallback (failed)
	// Both channels fall back and fail since payment reminder has no dedicated channels
	// Total: 4 metric events (1 email failure + 1 push failure + 2 fallbacks)
	t.metricHelper.EventuallyAssertSelectedCounterMetrics(
		map[string][]testutils.Label{
			notification.FailedNotificationMetric.GetCounterMetricKey(): {
				{
					LabelName:     "channel",
					LabelValue:    notichannel.EmailChannel.ToString(),
					ExpectedValue: 1,
				},
				{
					LabelName:     "channel",
					LabelValue:    notichannel.PushNotificationChannel.ToString(),
					ExpectedValue: 1,
				},
			},
			notification.FallBackToDefaultMetric.GetCounterMetricKey(): {
				{
					LabelName:     "channel",
					LabelValue:    notichannel.EmailChannel.ToString(),
					ExpectedValue: 1,
				},
				{
					LabelName:     "channel",
					LabelValue:    notichannel.PushNotificationChannel.ToString(),
					ExpectedValue: 1,
				},
			},
		}, 4,
	)
}

func callPaymentReminderNotification[T any](
	t *NotificationErrorITTestSuite,
	ctx context.Context,
	paymentReminder model.PaymentReminder) (resp T, statusCode int) {

	runningPort := t.cnt.NotificationContainer.HTTPServer.GetRunningPort()
	req := outgoinghttp.BuildBasicRequest(
		http.MethodPost,
		fmt.Sprintf("http://localhost%s/noti/payment-reminder", runningPort),
		outgoinghttp.WithAdditionalBody(paymentReminder),
	)

	client := &http.Client{}
	resp, statusCode, _ = outgoinghttp.CallHTTP[T](ctx, client, req)
	return
}
