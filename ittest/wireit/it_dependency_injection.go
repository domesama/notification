//go:build wireinject
// +build wireinject

package wireit

import (
	"github.com/domesama/notification/ittest/stub"
	applicationwire "github.com/domesama/notification/wire"
	"github.com/google/wire"
)

func InitNotificationITTestContainer() (
	NotificationITTestContainer, func(), error,
) {
	wire.Build(
		ITTestBindingSet,
		applicationwire.LocalDefaultChannelInvokerSet,
		wire.Struct(new(NotificationITTestContainer), "*"),
	)
	return NotificationITTestContainer{}, func() {}, nil
}

func InitPredicateNotificationITTestContainer(notificationStub *stub.PredicateDefaultNotificationChannel) (
	NotificationITTestWithPredicateContainer, func(), error,
) {
	wire.Build(
		ITTestBindingSet,
		stub.ProvidePredicateDefaultChannelInvokerSet,
		wire.Struct(new(NotificationITTestWithPredicateContainer), "*"),
	)
	return NotificationITTestWithPredicateContainer{}, func() {}, nil
}
