package repository

import (
	"context"

	"github.com/domesama/notification/entity"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// @@wire-struct@@
type EmailInfoRepository struct {
	DB *mongo.Database
}

func (r EmailInfoRepository) FindEmailInfoByUserID(
	ctx context.Context, userID string) (
	info entity.EmailInfo, err error,
) {
	err = r.DB.Collection("user_email").FindOne(ctx, bson.M{"user_id": userID}).Decode(&info)
	return
}
