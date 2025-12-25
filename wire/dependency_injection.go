//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/google/wire"
)

func StartNotificationContainer() (
	NotificationContainer, func(), error,
) {
	wire.Build(MainBindingSet, LocalDefaultChannelInvokerSet)
	return NotificationContainer{}, func() {}, nil
}

func StartLocalDBMigrationContainer() (
	LocalDBMigrationContainer, func(), error,
) {
	wire.Build(ConnectionSet, wire.Struct(new(LocalDBMigrationContainer), "*"))
	return LocalDBMigrationContainer{}, func() {}, nil
}
