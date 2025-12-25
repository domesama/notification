package emailtemplates

import (
	_ "embed"
	"testing"
	"time"

	"github.com/domesama/notification/entity"
	"github.com/domesama/notification/model"
	"github.com/stretchr/testify/assert"
)

//go:embed testdata/expected_purchase_notification.html
var expectedPurchaseNotificationHTML string

func TestGeneratePurchaseNotificationPage(t *testing.T) {
	purchase := model.PurchaseUpdate{
		OrderID:     "ORD-12345",
		BuyerID:     "buyer-001",
		ShopOwnerID: "shop-001",
		ProductName: "Premium Headphones",
		Amount:      299.99,
		Currency:    "USD",
		Status:      "pending",
		PurchasedAt: time.Date(2025, 12, 24, 10, 30, 0, 0, time.UTC),
	}

	receiverInfo := entity.EmailInfo{
		UserID: "shop-001",
		Email:  "shop@example.com",
		Name:   "John's Electronics",
	}

	actual := GeneratePurchaseNotificationPage(purchase, receiverInfo)

	assert.Equal(t, expectedPurchaseNotificationHTML, actual)
}

func TestGetStatusEmoji(t *testing.T) {
	tests := []struct {
		status string
		want   string
	}{
		{"pending", "🔔"},
		{"confirmed", "✅"},
		{"cancelled", "❌"},
		{"refunded", "💰"},
		{"completed", "🎉"},
		{"unknown", "📦"},
		{"PENDING", "🔔"}, // Test case insensitivity
	}

	for _, tt := range tests {
		t.Run(
			tt.status, func(t *testing.T) {
				assert.Equal(t, tt.want, getStatusEmoji(tt.status))
			},
		)
	}
}

func TestGetStatusText(t *testing.T) {
	tests := []struct {
		status string
		want   string
	}{
		{"pending", "New Order"},
		{"confirmed", "Order Confirmed"},
		{"cancelled", "Order Cancelled"},
		{"refunded", "Order Refunded"},
		{"completed", "Order Completed"},
		{"unknown", "Order Update"},
		{"CONFIRMED", "Order Confirmed"}, // Test case insensitivity
	}

	for _, tt := range tests {
		t.Run(
			tt.status, func(t *testing.T) {
				assert.Equal(t, tt.want, getStatusText(tt.status))
			},
		)
	}
}

func TestGetStatusMessage(t *testing.T) {
	tests := []struct {
		status string
		want   string
	}{
		{"pending", "You have received a new order! Please review and confirm it as soon as possible."},
		{"confirmed", "The order has been confirmed. Please prepare the items for shipment."},
		{"cancelled", "This order has been cancelled."},
		{"refunded", "A refund has been issued for this order."},
		{"completed", "Congratulations! This order has been completed successfully."},
		{"unknown", "There has been an update to this order."},
	}

	for _, tt := range tests {
		t.Run(
			tt.status, func(t *testing.T) {
				assert.Equal(t, tt.want, getStatusMessage(tt.status))
			},
		)
	}
}

func TestGetButtonText(t *testing.T) {
	tests := []struct {
		status string
		want   string
	}{
		{"pending", "Confirm Order"},
		{"confirmed", "Prepare Shipment"},
		{"cancelled", "Review Cancellation"},
		{"completed", "View Receipt"},
		{"unknown", "View Order Details"},
	}

	for _, tt := range tests {
		t.Run(
			tt.status, func(t *testing.T) {
				assert.Equal(t, tt.want, getButtonText(tt.status))
			},
		)
	}
}

func TestGenerateSubject(t *testing.T) {
	tests := []struct {
		name     string
		purchase model.PurchaseUpdate
		want     string
	}{
		{
			name:     "pending order",
			purchase: model.PurchaseUpdate{OrderID: "ORD-001", Status: "pending"},
			want:     "🔔 New Order - Order #ORD-001",
		},
		{
			name:     "confirmed order",
			purchase: model.PurchaseUpdate{OrderID: "ORD-002", Status: "confirmed"},
			want:     "✅ Order Confirmed - Order #ORD-002",
		},
		{
			name:     "cancelled order",
			purchase: model.PurchaseUpdate{OrderID: "ORD-003", Status: "cancelled"},
			want:     "❌ Order Cancelled - Order #ORD-003",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				assert.Equal(t, tt.want, GenerateSubject(tt.purchase))
			},
		)
	}
}
