package emailtemplates

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/domesama/notification/entity"
	"github.com/domesama/notification/model"
)

//go:embed purchase_email_template.html
var purchaseEmailTemplate string

func GenerateSubject(purchase model.PurchaseUpdate) string {
	emoji := getStatusEmoji(purchase.Status)
	statusText := getStatusText(purchase.Status)
	subject := fmt.Sprintf("%s %s - Order #%s", emoji, statusText, purchase.OrderID)
	return subject
}

func GeneratePurchaseNotificationPage(purchase model.PurchaseUpdate, receiverInfo entity.EmailInfo) string {
	html := purchaseEmailTemplate

	html = strings.ReplaceAll(html, "{{receiverName}}", receiverInfo.Name)
	html = strings.ReplaceAll(html, "{{statusMessage}}", getStatusMessage(purchase.Status))
	html = strings.ReplaceAll(html, "{{orderStatusText}}", getStatusText(purchase.Status))
	html = strings.ReplaceAll(html, "{{orderID}}", purchase.OrderID)
	html = strings.ReplaceAll(html, "{{productName}}", purchase.ProductName)
	html = strings.ReplaceAll(html, "{{status}}", purchase.Status)
	html = strings.ReplaceAll(html, "{{currency}}", purchase.Currency)
	html = strings.ReplaceAll(html, "{{amount}}", fmt.Sprintf("%.2f", purchase.Amount))
	html = strings.ReplaceAll(html, "{{purchasedAt}}", purchase.PurchasedAt.Format("2006-01-02 15:04:05"))
	html = strings.ReplaceAll(html, "{{buyerID}}", purchase.BuyerID)
	html = strings.ReplaceAll(
		html,
		"{{orderLink}}",
		fmt.Sprintf("https://somewhere-frontend.com/orders/%s", purchase.OrderID),
	)
	html = strings.ReplaceAll(html, "{{buttonText}}", getButtonText(purchase.Status))

	return html
}

func getStatusEmoji(status string) string {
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

func getStatusText(status string) string {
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

func getStatusMessage(status string) string {
	switch strings.ToLower(status) {
	case "pending":
		return "You have received a new order! Please review and confirm it as soon as possible."
	case "confirmed":
		return "The order has been confirmed. Please prepare the items for shipment."
	case "cancelled":
		return "This order has been cancelled."
	case "refunded":
		return "A refund has been issued for this order."
	case "completed":
		return "Congratulations! This order has been completed successfully."
	default:
		return "There has been an update to this order."
	}
}

func getButtonText(status string) string {
	switch strings.ToLower(status) {
	case "pending":
		return "Confirm Order"
	case "confirmed":
		return "Prepare Shipment"
	case "cancelled":
		return "Review Cancellation"
	case "completed":
		return "View Receipt"
	default:
		return "View Order Details"
	}
}
