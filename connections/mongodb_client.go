package connections

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// @@wire-name@@ name:"ConnectionSet"
func ProvideMongoClient(cfg MongoDBConfig) (*mongo.Client, func(), error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOpts := options.Client().
		ApplyURI(cfg.URI)

	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, func() {}, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, func() {}, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(ctx)
	}

	return client, cleanup, nil
}

// @@wire-name@@ name:"ConnectionSet"
func ProvideMongoDatabase(client *mongo.Client, cfg MongoDBConfig) *mongo.Database {
	return client.Database(cfg.Database)
}
