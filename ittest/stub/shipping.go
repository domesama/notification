package stub

import (
	"time"

	"github.com/domesama/notification/model"
)

func CreateShippingUpdate(orderID, customerID, shopOwnerID, trackingNumber, status, location string) model.ShippingUpdate {
	return model.ShippingUpdate{
		OrderID:           orderID,
		CustomerID:        customerID,
		ShopOwnerID:       shopOwnerID,
		TrackingNumber:    trackingNumber,
		Status:            status,
		Location:          location,
		EstimatedDelivery: time.Now().AddDate(0, 0, 3),
		UpdatedAt:         time.Now(),
	}
}
