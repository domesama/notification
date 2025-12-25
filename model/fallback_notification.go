package model

type CommonNotificationPayload struct {
	SenderID   string `json:"sender_id"`
	ReceiverID string `json:"receiver_id"`
	Title      string `json:"title"`
	Body       string `json:"body"`
}
