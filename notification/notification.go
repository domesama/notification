package notification

import (
	"context"
	"errors"
	"log/slog"

	"github.com/domesama/concurrent"
	"github.com/domesama/notification/notichannel"
	"github.com/hashicorp/go-multierror"
)

var ErrorAllChannelsFailed = errors.New("all notification channels failed")

// Notification handles sending notifications through multiple channels (email, push, etc.)
type Notification[T any] struct {
	NotificationConfig NotificationConfig
	NotificationMetric *NotificationMetric
	registeredChannels notichannel.ChannelInvokerSet[T]
	finalizedOptions   FinalizedNotificationOptions[T]
}

// NewNotificationSource creates a new notification instance with the given name and options
func NewNotificationSource[T any](name string, opts ...NotificationOption[T]) Notification[T] {

	finalizedOpts := finalizeNotificationOptions(opts...)

	return Notification[T]{
		NotificationConfig: NewNotificationConfig(name),
		NotificationMetric: NewNotificationMetrics(name),
		registeredChannels: make(notichannel.ChannelInvokerSet[T]),
		finalizedOptions:   finalizedOpts,
	}
}

// RegisterChannels sets the channel invokers for this notification, prioritizing over any defaults
func (n *Notification[T]) RegisterChannels(channels notichannel.ChannelInvokerSet[T]) {
	n.registeredChannels = channels
}

// InvokeNotifications sends notifications through all configured channels read from the env
// Falls back to default channels if no specific invoker is registered
// Returns ErrorAllChannelsFailed if all channels fail, or partial errors otherwise
func (n *Notification[T]) InvokeNotifications(ctx context.Context, payload T) error {
	tasks := make([]*concurrent.Task, 0)

	// Build tasks for each configured channel
	for _, channelType := range n.NotificationConfig.NotificationChannels {

		invoker, exists := n.registeredChannels[channelType]
		// No specific invoker registered, fall back to default channel
		if !exists {
			n.NotificationMetric.IncrementDefaultChannelFallbackCounter(ctx, channelType)
			tasks = append(tasks, n.getDefaultTask(ctx, channelType, payload))
			continue
		}

		task := createTaskFromInvoker(n.NotificationMetric, channelType, payload, invoker)
		tasks = append(tasks, task)
	}

	// Execute all tasks concurrently
	err := concurrent.NewGroup(ctx).Exec(tasks...)

	// If all channels failed, return a specific error
	if err != nil && err.Len() == len(n.NotificationConfig.NotificationChannels) {
		return multierror.Append(ErrorAllChannelsFailed)
	}

	return err
}

func (n *Notification[T]) getDefaultTask(
	ctx context.Context,
	channelType notichannel.ChannelType,
	payload T) *concurrent.Task {

	if n.finalizedOptions.transformToCommonPayloadFn == nil || n.finalizedOptions.defaultInvokers == nil {
		slog.Warn("No default channels found for type, no default was registered", "channelType", channelType)
		n.NotificationMetric.IncrementNoDefaultFound(ctx)
		return nil
	}

	defaultPayload := n.finalizedOptions.transformToCommonPayloadFn(payload)

	invoker, exists := n.finalizedOptions.defaultInvokers[channelType]
	if !exists {
		slog.Warn("No default channels found for type", "channelType", channelType)
		n.NotificationMetric.IncrementNoDefaultFound(ctx)
		return nil
	}

	return createTaskFromInvoker(n.NotificationMetric, channelType, defaultPayload, invoker)
}

// createTaskFromInvoker wraps a channel invoker in a concurrent task
func createTaskFromInvoker[T any](
	notiMetric *NotificationMetric,
	channelType notichannel.ChannelType,
	payload T,
	invoker notichannel.ChannelInvoker[T]) *concurrent.Task {

	task := func(ctx context.Context) error {
		err := invoker(ctx, payload)
		if err != nil {
			notiMetric.IncrementFailed(ctx, channelType)
			return notichannel.NewChannelError(channelType, err)
		}
		notiMetric.IncrementSuccess(ctx, channelType)
		return nil
	}
	return concurrent.NewTask(task)
}
