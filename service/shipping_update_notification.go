package service

import (
	"context"
	"fmt"

	"github.com/domesama/notification/model"
	"github.com/domesama/notification/notichannel"
	"github.com/domesama/notification/notification"
)

type ShippingUpdateNotificationService struct {
	notification.Notification[model.ShippingUpdate]
}

func ProvideShippingUpdateNotificationService(
	defaultInvokers notichannel.DefaultChannelInvokerSet,
) ShippingUpdateNotificationService {

	notificationSource := notification.NewNotificationSource[model.ShippingUpdate](
		"SHIPPING_UPDATE",
		notification.WithDefaultChannel(defaultInvokers, shippingUpdateToCommonNotificationPayload),
	)

	return ShippingUpdateNotificationService{Notification: notificationSource}
}

func (c ShippingUpdateNotificationService) NotifyShippingUpdateToAllChannels(
	ctx context.Context,
	shippingUpdate model.ShippingUpdate) error {
	return c.InvokeNotifications(ctx, shippingUpdate)
}

func shippingUpdateToCommonNotificationPayload(shippingUpdate model.ShippingUpdate) model.CommonNotificationPayload {
	title := "Shipping Update"
	body := fmt.Sprintf(
		"Order #%s: Status updated to %s",
		shippingUpdate.OrderID,
		shippingUpdate.Status,
	)

	if shippingUpdate.Location != "" {
		body = fmt.Sprintf("%s at %s", body, shippingUpdate.Location)
	}

	if shippingUpdate.TrackingNumber != "" {
		body = fmt.Sprintf("%s (Tracking: %s)", body, shippingUpdate.TrackingNumber)
	}

	if !shippingUpdate.EstimatedDelivery.IsZero() {
		body = fmt.Sprintf(
			"%s. Estimated delivery: %s",
			body,
			shippingUpdate.EstimatedDelivery.Format("2006-01-02"),
		)
	}

	return model.CommonNotificationPayload{
		SenderID:   shippingUpdate.ShopOwnerID,
		ReceiverID: shippingUpdate.CustomerID,
		Title:      title,
		Body:       body,
	}
}
