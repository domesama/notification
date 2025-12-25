package wire

import (
	"github.com/domesama/doakes/doakeswire"
	doakes "github.com/domesama/doakes/server"
	"github.com/domesama/notification/httpserverwrapper"
	"github.com/google/wire"
	"go.mongodb.org/mongo-driver/mongo"
)

//go:generate wireprovider -source_root ../ -out ../wire/providers.go -go_module_name "github.com/domesama/notification" -out_package "github.com/domesama/notification/wire"

type NotificationContainer struct {
	httpserverwrapper.HTTPServer
	*doakes.TelemetryServer
}

type LocalDBMigrationContainer struct {
	DB *mongo.Database
}

var MainBindingSet = wire.NewSet(
	LibSet,
	ConnectionSet,
	HTTPServerSet,
	ProviderSet,
	wire.Struct(new(NotificationContainer), "*"),
)

var LibSet = wire.NewSet(
	doakeswire.TelemetrySetWithAutoStart,
)
