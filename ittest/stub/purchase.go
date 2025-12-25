package stub

import (
	"time"

	"github.com/domesama/notification/model"
)

func CreatePurchaseUpdate(orderID, buyerID, shopOwnerID, productName string, amount float64,
	currency, status string) model.PurchaseUpdate {
	return model.PurchaseUpdate{
		OrderID:     orderID,
		BuyerID:     buyerID,
		ShopOwnerID: shopOwnerID,
		ProductName: productName,
		Amount:      amount,
		Currency:    currency,
		Status:      status,
		PurchasedAt: time.Now(),
	}
}
