package email

import (
	"bytes"
	"context"
	"time"

	"github.com/domesama/notification/entity"
	"github.com/wneessen/go-mail"
	"go.mongodb.org/mongo-driver/mongo"
)

type LocalEmailSender struct {
	FromAddress string
	FromName    string
	collection  *mongo.Collection
}

type EmailDoc struct {
	EmailID   string    `bson:"_id,omitempty"`
	Timestamp time.Time `bson:"timestamp"`
	From      string    `bson:"from"`
	To        string    `bson:"to"`
	Body      string    `bson:"body"`
}

func ProvideLocalEmailSender(db *mongo.Database) LocalEmailSender {
	collection := db.Collection("local_notifications_email")

	return LocalEmailSender{
		FromAddress: "local@notification.test",
		FromName:    "Local Notification System",
		collection:  collection,
	}
}

func (l LocalEmailSender) SimulateEmailSendingLocally(
	ctx context.Context,
	receiverEmailInfo entity.EmailInfo,
	msg *mail.Msg) error {
	// Encode the entire email message into bytes to store in the database
	var buf bytes.Buffer
	if _, err := msg.WriteTo(&buf); err != nil {
		return err
	}

	doc := EmailDoc{
		Timestamp: time.Now(),
		From:      l.FromAddress,
		To:        receiverEmailInfo.Email,
		Body:      string(buf.Bytes()),
	}

	_, err := l.collection.InsertOne(ctx, doc)
	return err
}
