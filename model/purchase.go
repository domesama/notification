package model

import "time"

// PurchaseUpdate represents the payload for purchase notifications & email
type PurchaseUpdate struct {
	OrderID     string    `json:"order_id" binding:"required"`
	BuyerID     string    `json:"buyer_id" binding:"required"`
	ShopOwnerID string    `json:"shop_owner_id" binding:"required"`
	ProductName string    `json:"product_name" binding:"required"`
	Amount      float64   `json:"amount" binding:"required"`
	Currency    string    `json:"currency" binding:"required"`
	Status      string    `json:"status" binding:"required"`
	PurchasedAt time.Time `json:"purchased_at"`
}
