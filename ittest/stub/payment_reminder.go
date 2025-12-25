package stub

import (
	"time"

	"github.com/domesama/notification/model"
)

func CreatePaymentReminder(orderID, customerID, shopOwnerID string, amount float64, currency string,
	daysOverdue int) model.PaymentReminder {
	return model.PaymentReminder{
		OrderID:     orderID,
		CustomerID:  customerID,
		ShopOwnerID: shopOwnerID,
		Amount:      amount,
		Currency:    currency,
		DueDate:     time.Now().AddDate(0, 0, -daysOverdue),
		DaysOverdue: daysOverdue,
	}
}
