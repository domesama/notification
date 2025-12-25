package service

import (
	"context"
	"fmt"

	"github.com/domesama/notification/model"
	"github.com/domesama/notification/notichannel"
	"github.com/domesama/notification/notification"
)

type PaymentReminderNotificationService struct {
	notification.Notification[model.PaymentReminder]
}

func ProvidePaymentReminderNotificationService(
	defaultInvokers notichannel.DefaultChannelInvokerSet,
) PaymentReminderNotificationService {

	notificationSource := notification.NewNotificationSource[model.PaymentReminder](
		"PAYMENT_REMINDER",
		notification.WithDefaultChannel(defaultInvokers, paymentReminderToCommonNotificationPayload),
	)

	return PaymentReminderNotificationService{Notification: notificationSource}
}

func (c PaymentReminderNotificationService) NotifyPaymentReminderToAllChannels(
	ctx context.Context,
	paymentReminder model.PaymentReminder) error {
	return c.InvokeNotifications(ctx, paymentReminder)
}

func paymentReminderToCommonNotificationPayload(paymentReminder model.PaymentReminder) model.CommonNotificationPayload {
	title := "Payment Reminder"
	body := fmt.Sprintf(
		"Order #%s: Payment of %.2f %s is due on %s",
		paymentReminder.OrderID,
		paymentReminder.Amount,
		paymentReminder.Currency,
		paymentReminder.DueDate.Format("2006-01-02"),
	)

	if paymentReminder.DaysOverdue > 0 {
		title = "Overdue Payment Reminder"
		body = fmt.Sprintf(
			"Order #%s: Payment of %.2f %s is %d days overdue",
			paymentReminder.OrderID,
			paymentReminder.Amount,
			paymentReminder.Currency,
			paymentReminder.DaysOverdue,
		)
	}

	return model.CommonNotificationPayload{
		SenderID:   paymentReminder.ShopOwnerID,
		ReceiverID: paymentReminder.CustomerID,
		Title:      title,
		Body:       body,
	}
}
