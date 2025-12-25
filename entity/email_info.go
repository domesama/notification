package entity

type EmailInfo struct {
	UserID string `bson:"user_id"`
	Email  string `bson:"email"`
	Name   string `bson:"name"`
}
