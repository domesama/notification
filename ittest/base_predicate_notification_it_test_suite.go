package ittest

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/domesama/notification/ittest/stub"
	"github.com/domesama/notification/ittest/wireit"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/suite"
)

type BasePredicateNotificationITTestSuite struct {
	suite.Suite
	cnt                    wireit.NotificationITTestWithPredicateContainer
	stubDefaultNotiChannel *stub.PredicateDefaultNotificationChannel
}

func (t *BasePredicateNotificationITTestSuite) SetupSuite() {
	t.NoError(godotenv.Load("../.env.integration"))
	t.WithPrefixedMongoDatabase()

	t.stubDefaultNotiChannel = &stub.PredicateDefaultNotificationChannel{}
	cnt, cleanUp, err := wireit.InitPredicateNotificationITTestContainer(t.stubDefaultNotiChannel)
	t.NoError(err)
	t.T().Cleanup(cleanUp)

	t.cnt = cnt
	t.Eventually(func() bool { return t.cnt.TelemetryServer.GetRunningPort() != 0 }, time.Second, time.Millisecond*100)
	t.cnt.TelemetryServer.EnableHealthCheck()
}

func (t *BasePredicateNotificationITTestSuite) WithPrefixedMongoDatabase() {
	t.NoError(os.Setenv("MONGO_DATABASE", fmt.Sprintf("%s_%d", t.T().Name(), os.Getpid())))
}

func (t *BasePredicateNotificationITTestSuite) TearDownSuite() {
	t.NoError(t.cnt.Database.Drop(context.Background()))
}
