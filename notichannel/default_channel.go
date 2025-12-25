package notichannel

import "github.com/domesama/notification/model"

type (
	DefaultChannelInvokerSet                    ChannelInvokerSet[model.CommonNotificationPayload]
	TransformToCommonNotificationPayload[T any] func(payload T) (defaultPayload model.CommonNotificationPayload)
)

// @@wire-struct@@
type DefaultLocalNotificationChannel struct {
	DefaultEmailChannel
	DefaultPushChannel
}

// @@wire-name@@ name:"LocalDefaultChannelInvokerSet"
func ProvideLocalDefaultChannelInvokerSet(defaultChannel DefaultLocalNotificationChannel) DefaultChannelInvokerSet {
	return defaultChannel.GetDefaultChannelInvokerSet()
}

func (f DefaultLocalNotificationChannel) GetDefaultChannelInvokerSet() DefaultChannelInvokerSet {
	return DefaultChannelInvokerSet{
		EmailChannel:            f.SendEmail,
		PushNotificationChannel: f.SendPushNotification,
	}
}
