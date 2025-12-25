package ittest

import (
	"context"

	"testing"

	"github.com/domesama/notification/ittest/stub"
	"github.com/domesama/notification/model"
	"github.com/domesama/notification/notichannel"
	"github.com/domesama/notification/notification"
	"github.com/domesama/notification/utils/testutils"
	"github.com/stretchr/testify/suite"
)

type ChatNotificationITTestSuite struct {
	BaseNotificationITTestSuite
	metricHelper testutils.MetricHelper[notification.NotificationMetric]
}

func (t *ChatNotificationITTestSuite) SetupSuite() {
	t.BaseNotificationITTestSuite.SetupSuite()

	t.metricHelper = testutils.NewMetricHelper(
		t.T(),
		t.cnt.TelemetryServer,
		t.cnt.ChatNotificationService.NotificationMetric,
		notification.NewNotificationMetrics,
	)
}

func TestChatNotificationITTestSuite(t *testing.T) {
	suite.Run(t, new(ChatNotificationITTestSuite))
}

func (t *ChatNotificationITTestSuite) TestChatNotification() {
	ctx := context.Background()

	t.metricHelper.ResetMetric()

	// Setup: Generate device tokens and email info for receiver
	receiverID := "Mr.B"
	stub.GenerateUserDeviceTokens(ctx, t.cnt.Database, receiverID, 3)
	stub.GenerateUserEmailInfo(ctx, t.cnt.Database, receiverID)

	// Create test chat messages
	chatMessages := stub.CreateChatMessages(
		"Mr.A", "Mr.B",
		"Hello",
		"How are you?",
		"Goodbye",
	)

	port := t.cnt.NotificationContainer.HTTPServer.GetRunningPort()
	CallNotificationAPI(t.T(), ctx, port, "/chat", chatMessages...)

	t.AssertChatNotificationMetrics()
	t.AssertPushNotificationBody(ctx, getChatMessageContent(chatMessages...)...)
	t.AssertEmailNotificationSent(ctx, receiverID, len(chatMessages))
}

func (t *ChatNotificationITTestSuite) AssertChatNotificationMetrics() {
	// Assert 3 successful email notifications (via default fallback)
	// Assert 3 successful push notifications (via default fallback)
	// Assert 3 fallbacks to default email channel
	// Total: 9 metric events (3 emails + 3 push + 3 email fallbacks)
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
			notification.FallBackToDefaultMetric.GetCounterMetricKey(): {
				{LabelName: "channel", LabelValue: notichannel.EmailChannel.ToString(), ExpectedValue: 3},
			},
		}, 9,
	)
}

func getChatMessageContent(chatMessages ...model.ChatMessage) []string {
	contents := make([]string, len(chatMessages))
	for i, msg := range chatMessages {
		contents[i] = msg.Content
	}
	return contents
}
