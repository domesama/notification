package ittest

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/domesama/notification/ittest/wireit"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/suite"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type BaseNotificationITTestSuite struct {
	suite.Suite
	cnt wireit.NotificationITTestContainer
}

func (t *BaseNotificationITTestSuite) SetupSuite() {
	t.NoError(godotenv.Load("../.env.integration"))

	t.WithPrefixedMongoDatabase()
	cnt, cleanUp, err := wireit.InitNotificationITTestContainer()
	t.NoError(err)
	t.T().Cleanup(cleanUp)

	t.cnt = cnt
	t.Eventually(func() bool { return t.cnt.TelemetryServer.GetRunningPort() != 0 }, time.Second, time.Millisecond*100)
	t.cnt.TelemetryServer.EnableHealthCheck()
}

func (t *BaseNotificationITTestSuite) WithPrefixedMongoDatabase() {
	t.NoError(os.Setenv("MONGO_DATABASE", fmt.Sprintf("%s_%d", t.T().Name(), os.Getpid())))
}

func (t *BaseNotificationITTestSuite) TearDownSuite() {
	t.NoError(t.cnt.Database.Drop(context.Background()))
}

func (t *BaseNotificationITTestSuite) AssertPushNotificationBody(
	ctx context.Context,
	expectedPushNotiBodies ...string,
) {
	cursor, err := t.cnt.Database.Collection("local_notifications_push").Aggregate(
		ctx, mongo.Pipeline{
			bson.D{{"$group", bson.M{"_id": "$token", "bodies": bson.M{"$addToSet": "$body"}}}},
		},
	)
	t.NoError(err)

	type GroupResult struct {
		Bodies []string `bson:"bodies"`
	}
	var groupedResults []GroupResult
	t.NoError(cursor.All(ctx, &groupedResults))

	for _, expectedPushNotiBody := range expectedPushNotiBodies {
		for _, result := range groupedResults {
			t.Contains(result.Bodies, expectedPushNotiBody)
		}
	}
}

func (t *BaseNotificationITTestSuite) AssertEmailNotificationSent(
	ctx context.Context,
	receiverID string,
	expectedCount int,
) {
	expectedEmail := fmt.Sprintf("%s@example.com", receiverID)
	count, err := t.cnt.Database.Collection("local_notifications_email").CountDocuments(
		ctx,
		bson.M{"to": expectedEmail},
	)
	t.NoError(err)
	t.Equal(int64(expectedCount), count)
}
