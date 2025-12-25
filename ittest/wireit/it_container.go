package wireit

import (
	applicationwire "github.com/domesama/notification/wire"
	"github.com/google/wire"
	"go.mongodb.org/mongo-driver/mongo"
)

type NotificationITTestContainer struct {
	applicationwire.NotificationContainer
	applicationwire.Locator

	*mongo.Database
}

type NotificationITTestWithPredicateContainer struct {
	applicationwire.NotificationContainer
	applicationwire.Locator

	*mongo.Database
}

var ITTestBindingSet = wire.NewSet(
	applicationwire.MainBindingSet,
	wire.Struct(new(applicationwire.Locator), "*"),
)
