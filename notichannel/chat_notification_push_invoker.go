package notichannel

import (
	"context"
	"fmt"

	"firebase.google.com/go/v4/messaging"
	"github.com/domesama/notification/entity"
	"github.com/domesama/notification/model"
	"github.com/domesama/notification/notichannel/pushnoti"
	repo "github.com/domesama/notification/repository"
	"github.com/domesama/notification/utils"
)

// @@wire-struct@@
type ChatPushNotificationChannel struct {
	PushSender      pushnoti.LocalPushNotification
	DeviceTokenRepo repo.DeviceTokenRepository
}

func (c ChatPushNotificationChannel) SendChatPushNotification(ctx context.Context,
	chatMessage model.ChatMessage) error {
	receiverDeviceTokens, err := c.DeviceTokenRepo.FindDeviceTokensByUserID(ctx, chatMessage.ReceiverID)
	if err != nil {
		return err
	}

	pushNotificationFn := func(deviceToken entity.DeviceToken) error {
		msg := c.generatePushMessage(chatMessage, deviceToken)
		return c.PushSender.SimulatePushNotificationLocally(ctx, msg)
	}

	return pushnoti.ConcurrentlyPushNotifications(ctx, pushNotificationFn, receiverDeviceTokens...)
}

func (c ChatPushNotificationChannel) generatePushMessage(
	chatMessage model.ChatMessage,
	deviceToken entity.DeviceToken) *messaging.Message {

	title, body := c.generateContent(chatMessage)

	return &messaging.Message{
		Token: deviceToken.Token,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
	}
}

func (c ChatPushNotificationChannel) generateContent(chatMessage model.ChatMessage) (title, body string) {
	title = fmt.Sprintf("💬 New message from %s", chatMessage.SenderID)
	body = utils.Truncate(chatMessage.Content, 100)

	return title, body
}
