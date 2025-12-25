package service

import (
	"context"

	"github.com/domesama/notification/model"
	"github.com/domesama/notification/notichannel"
	"github.com/domesama/notification/notification"
)

type PurchaseNotificationService struct {
	notification.Notification[model.PurchaseUpdate]
}

func ProvidePurchaseNotificationService(
	emailChannel notichannel.PurchaseEmailChannel,
	pushChannel notichannel.PurchasePushChannel,
) PurchaseNotificationService {

	notificationSource := notification.NewNotificationSource[model.PurchaseUpdate](
		"PURCHASE",
	)

	notificationSource.RegisterChannels(
		notichannel.ChannelInvokerSet[model.PurchaseUpdate]{
			notichannel.EmailChannel:            emailChannel.SendPurchasedEmail,
			notichannel.PushNotificationChannel: pushChannel.SendPurchasePushNotification,
		},
	)

	return PurchaseNotificationService{Notification: notificationSource}
}

func (s PurchaseNotificationService) NotifyPurchaseUpdateToAllChannels(
	ctx context.Context,
	purchaseUpdate model.PurchaseUpdate) error {
	return s.InvokeNotifications(ctx, purchaseUpdate)
}
