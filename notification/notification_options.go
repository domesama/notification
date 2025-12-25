package notification

import (
	"github.com/domesama/notification/notichannel"
)

type (
	FinalizedNotificationOptions[T any] struct {
		transformToCommonPayloadFn notichannel.TransformToCommonNotificationPayload[T]
		defaultInvokers            notichannel.DefaultChannelInvokerSet
	}

	NotificationOption[T any] func(*FinalizedNotificationOptions[T])
)

func finalizeNotificationOptions[T any](opts ...NotificationOption[T]) FinalizedNotificationOptions[T] {
	finalizedOpts := FinalizedNotificationOptions[T]{}

	for _, opt := range opts {
		opt(&finalizedOpts)
	}
	return finalizedOpts
}

// WithDefaultChannel sets the default channel invokers in case specific invokers are not registered and are ok with the default ones
// This requires a transform function to convert the specific payload type T to a common notification payload
func WithDefaultChannel[T any](
	defaultInvokers notichannel.DefaultChannelInvokerSet,
	transformFn notichannel.TransformToCommonNotificationPayload[T],
) NotificationOption[T] {

	return func(finalizedOpts *FinalizedNotificationOptions[T]) {
		finalizedOpts.defaultInvokers = defaultInvokers
		finalizedOpts.transformToCommonPayloadFn = transformFn
	}

}
