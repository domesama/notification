package pushnoti

import (
	"context"

	"github.com/domesama/concurrent"
	"github.com/domesama/notification/entity"
)

// ConcurrentlyPushNotifications pushes notifications to multiple device tokens concurrently in case some clients do not support batch sending.
func ConcurrentlyPushNotifications(
	ctx context.Context,
	pushNotificationFn func(entity.DeviceToken) error,
	deviceTokens ...entity.DeviceToken) error {

	tasks := make([]*concurrent.Task, 0)

	for _, deviceToken := range deviceTokens {
		task := concurrent.NewTask(
			func(ctx context.Context) error {
				return pushNotificationFn(deviceToken)
			},
		)

		tasks = append(tasks, task)
	}

	multiErr := concurrent.NewGroup(ctx).Exec(tasks...)

	// Since the notification are for the same receiver (but just different device tokens) if some notifications are sent successfully, we do not treat it as a full failure.
	if multiErr != nil && multiErr.Len() < len(deviceTokens) {
		return nil
	}

	return multiErr.ErrorOrNil()
}
