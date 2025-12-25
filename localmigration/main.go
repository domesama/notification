package main

import (
	"context"

	"github.com/domesama/notification/ittest/stub"
	"github.com/domesama/notification/wire"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load("./.env.local"); err != nil {
		panic(err)
	}
	cnt, cleanUp, err := wire.StartLocalDBMigrationContainer()
	defer cleanUp()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
	stub.GenerateUserEmailInfo(ctx, cnt.DB, "user-1")
	stub.GenerateUserDeviceTokens(ctx, cnt.DB, "user-1", 3)
}
