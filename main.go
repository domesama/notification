package main

import (
	"log/slog"

	"github.com/domesama/notification/utils"
	"github.com/domesama/notification/wire"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load("./.env.local"); err != nil {
		panic(err)
	}
	cnt, cleanup, err := wire.StartNotificationContainer()
	defer cleanup()

	if err != nil {
		slog.Error("cannot initialize server")
		panic(err)
	}

	cnt.TelemetryServer.EnableHealthCheck()
	utils.WaitForTerminatingSignal()
}
