package stub

import (
	"context"
	"fmt"

	"github.com/domesama/notification/entity"
	"go.mongodb.org/mongo-driver/mongo"
)

func GenerateUserEmailInfo(ctx context.Context, database *mongo.Database, userID string) {
	emailInfo := entity.EmailInfo{
		UserID: userID,
		Email:  fmt.Sprintf("%s@example.com", userID),
	}

	_, err := database.Collection("user_email").InsertOne(ctx, emailInfo)
	if err != nil {
		panic(err)
	}
}
