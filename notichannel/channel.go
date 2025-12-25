package notichannel

import (
	"context"
)

type (
	ChannelType              string
	ChannelInvoker[T any]    func(ctx context.Context, payload T) error
	ChannelInvokerSet[T any] map[ChannelType]ChannelInvoker[T]
)

const (
	EmailChannel            ChannelType = "email"
	PushNotificationChannel ChannelType = "push"
)

func (ct ChannelType) ToString() string {
	return string(ct)
}

func (ct *ChannelType) Decode(value string) error {
	*ct = ChannelType(value)
	return nil
}
