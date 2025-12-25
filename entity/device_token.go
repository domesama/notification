package entity

type DeviceToken struct {
	UserID string `bson:"user_id"`
	Token  string `bson:"token"`
	Device string `bson:"device"` // e.g., "ios", "android", "web"
}
