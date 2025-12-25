package notichannel

import (
	"context"

	"firebase.google.com/go/v4/messaging"
	"github.com/domesama/notification/entity"
	"github.com/domesama/notification/model"
	"github.com/domesama/notification/notichannel/pushnoti"
	service "github.com/domesama/notification/repository"
)

// @@wire-struct@@
type DefaultPushChannel struct {
	pushnoti.LocalPushNotification
	service.DeviceTokenRepository
}

func (f DefaultPushChannel) SendPushNotification(
	ctx context.Context,
	payload model.CommonNotificationPayload) (err error) {

	receiverDeviceTokens, err := f.FindDeviceTokensByUserID(ctx, payload.ReceiverID)
	if err != nil {
		return
	}

	pushNotificationFn := func(deviceToken entity.DeviceToken) error {
		msg := f.GeneratePushMessage(payload, deviceToken)
		return f.SimulatePushNotificationLocally(ctx, msg)
	}

	return pushnoti.ConcurrentlyPushNotifications(ctx, pushNotificationFn, receiverDeviceTokens...)
}

func (f DefaultPushChannel) GeneratePushMessage(
	payload model.CommonNotificationPayload,
	receiverDeviceToken entity.DeviceToken) *messaging.Message {

	return &messaging.Message{
		Token: receiverDeviceToken.Token,
		Notification: &messaging.Notification{
			Title: payload.Title,
			Body:  payload.Body,
		},
		Data: map[string]string{
			"sender_id":   payload.SenderID,
			"receiver_id": payload.ReceiverID,
		},
	}
}
