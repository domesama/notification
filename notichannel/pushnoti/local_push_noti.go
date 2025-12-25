package pushnoti

import (
	"context"
	"time"

	"firebase.google.com/go/v4/messaging"
	"go.mongodb.org/mongo-driver/mongo"
)

// LocalPushNotification simulates push notifications by storing them in a MongoDB collection.
// @@wire-struct@@
type LocalPushNotification struct {
	DB *mongo.Database
}

type PushNotificationDoc struct {
	MessageID string            `bson:"_id,omitempty"`
	Token     string            `bson:"token"`
	Title     string            `bson:"title"`
	Body      string            `bson:"body"`
	Metadata  map[string]string `bson:"metadata,omitempty"`
	CreatedAt time.Time         `bson:"created_at"`
}

func (l LocalPushNotification) SimulatePushNotificationLocally(ctx context.Context, msg *messaging.Message) error {
	doc := PushNotificationDoc{
		CreatedAt: time.Now(),
		Token:     msg.Token,
	}

	if msg.Notification != nil {
		doc.Title = msg.Notification.Title
		doc.Body = msg.Notification.Body
	}

	if msg.Data != nil {
		doc.Metadata = msg.Data
	}

	if _, err := l.DB.Collection("local_notifications_push").InsertOne(ctx, doc); err != nil {
		return err
	}

	return nil
}
