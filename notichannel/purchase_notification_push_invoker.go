package notichannel

import (
	"context"
	"fmt"
	"strings"

	"firebase.google.com/go/v4/messaging"
	"github.com/domesama/notification/entity"
	"github.com/domesama/notification/model"
	"github.com/domesama/notification/notichannel/pushnoti"
	repo "github.com/domesama/notification/repository"
)

// @@wire-struct@@
type PurchasePushChannel struct {
	PushSender      pushnoti.LocalPushNotification
	DeviceTokenRepo repo.DeviceTokenRepository
}

func (c PurchasePushChannel) SendPurchasePushNotification(ctx context.Context, purchase model.PurchaseUpdate) error {
	receiverDeviceTokens, err := c.DeviceTokenRepo.FindDeviceTokensByUserID(ctx, purchase.ShopOwnerID)
	if err != nil {
		return err
	}

	pushNotificationFn := func(deviceToken entity.DeviceToken) error {
		msg := c.generatePushMessage(purchase, deviceToken)
		return c.PushSender.SimulatePushNotificationLocally(ctx, msg)
	}

	return pushnoti.ConcurrentlyPushNotifications(ctx, pushNotificationFn, receiverDeviceTokens...)
}

func (c PurchasePushChannel) generatePushMessage(
	purchase model.PurchaseUpdate,
	deviceToken entity.DeviceToken) *messaging.Message {

	title, body := c.generateContent(purchase)

	return &messaging.Message{
		Token: deviceToken.Token,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data: c.generateData(purchase),
	}
}

func (c PurchasePushChannel) generateContent(purchase model.PurchaseUpdate) (title, body string) {
	emoji := c.getStatusEmoji(purchase.Status)
	statusText := c.getStatusText(purchase.Status)

	title = fmt.Sprintf("%s %s", emoji, statusText)

	body = fmt.Sprintf(
		"Order #%s: %s - %s %.2f",
		purchase.OrderID,
		purchase.ProductName,
		purchase.Currency,
		purchase.Amount,
	)

	return title, body
}

func (c PurchasePushChannel) generateData(purchase model.PurchaseUpdate) map[string]string {
	return map[string]string{
		"type":      "purchase_update",
		"order_id":  purchase.OrderID,
		"status":    purchase.Status,
		"amount":    fmt.Sprintf("%.2f", purchase.Amount),
		"deep_link": fmt.Sprintf("wongnai://orders/%s", purchase.OrderID),
	}
}

func (c PurchasePushChannel) getStatusEmoji(status string) string {
	switch strings.ToLower(status) {
	case "pending":
		return "🔔"
	case "confirmed":
		return "✅"
	case "cancelled":
		return "❌"
	case "refunded":
		return "💰"
	case "completed":
		return "🎉"
	default:
		return "📦"
	}
}

func (c PurchasePushChannel) getStatusText(status string) string {
	switch strings.ToLower(status) {
	case "pending":
		return "New Order"
	case "confirmed":
		return "Order Confirmed"
	case "cancelled":
		return "Order Cancelled"
	case "refunded":
		return "Order Refunded"
	case "completed":
		return "Order Completed"
	default:
		return "Order Update"
	}
}
