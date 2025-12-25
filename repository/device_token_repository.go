package repository

import (
	"context"

	"github.com/domesama/notification/entity"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @@wire-struct@@
type DeviceTokenRepository struct {
	DB *mongo.Database
}

func (r DeviceTokenRepository) FindDeviceTokensByUserID(ctx context.Context, userID string) (
	deviceToken []entity.DeviceToken, err error,
) {
	cursor, err := r.DB.Collection("user_device_tokens").Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return
	}
	defer func() { _ = cursor.Close(ctx) }()

	err = cursor.All(ctx, &deviceToken)
	return
}
