package model

import (
	"time"
)

type ChatMessage struct {
	MessageID  string    `json:"message_id"`
	CreatedAt  time.Time `json:"created_at"`
	Content    string    `json:"content" binding:"required"`
	SenderID   string    `json:"sender_id" binding:"required"`
	ReceiverID string    `json:"receiver_id" binding:"required"`
}
