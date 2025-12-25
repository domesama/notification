package service

import (
	"context"

	"github.com/domesama/notification/model"
	"github.com/domesama/notification/notichannel"
	"github.com/domesama/notification/notification"
)

type ChatNotificationService struct {
	notification.Notification[model.ChatMessage]
}

func ProvideChatNotificationService(
	defaultInvokers notichannel.DefaultChannelInvokerSet,
	pushChannel notichannel.ChatPushNotificationChannel,
) ChatNotificationService {

	notificationSource := notification.NewNotificationSource[model.ChatMessage](
		"CHAT",
		notification.WithDefaultChannel(defaultInvokers, chatMessageToCommonNotificationPayload),
	)

	notificationSource.RegisterChannels(
		notichannel.ChannelInvokerSet[model.ChatMessage]{
			notichannel.PushNotificationChannel: pushChannel.SendChatPushNotification,
		},
	)

	return ChatNotificationService{Notification: notificationSource}
}

func (c ChatNotificationService) NotifyChatMessageToAllChannels(
	ctx context.Context,
	chatMessage model.ChatMessage) error {
	return c.InvokeNotifications(ctx, chatMessage)
}

func chatMessageToCommonNotificationPayload(chatMessage model.ChatMessage) model.CommonNotificationPayload {
	return model.CommonNotificationPayload{
		SenderID:   chatMessage.SenderID,
		ReceiverID: chatMessage.ReceiverID,
		Title:      "You've got a new message",
		Body:       chatMessage.Content,
	}
}
