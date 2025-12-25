package stub

import (
	"context"
	"fmt"

	"github.com/domesama/notification/entity"
	"go.mongodb.org/mongo-driver/mongo"
)

func GenerateUserDeviceTokens(ctx context.Context, database *mongo.Database, userID string, count int) {
	devices := []string{"ios", "android", "web"}
	deviceTokens := make([]any, count)

	for i := 0; i < count; i++ {
		deviceTokens[i] = entity.DeviceToken{
			UserID: userID,
			Token:  fmt.Sprintf("device-token-%s-%d", userID, i+1),
			Device: devices[i%len(devices)],
		}

	}

	_, err := database.Collection("user_device_tokens").InsertMany(ctx, deviceTokens)
	if err != nil {
		panic(err)
	}
}
