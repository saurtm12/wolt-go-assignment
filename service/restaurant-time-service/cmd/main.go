package main

import (
	"context"
	"os/signal"
	"syscall"

	"wolt.com/restaurant/opening-hours/pkg/logging"
	"wolt.com/restaurant/opening-hours/service/restaurant-time-service/internal/app"
)

func main() {
	logger := logging.GetLoggerFromEnv(app.AppName)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	appCtx := app.NewContext()

	go func() {
		err := app.SetupAndRun(ctx, logger, appCtx, stop)
		if err != nil {
			logger.Fatalf("Service failed to setup: %s", err)
		}
	}()
	<-ctx.Done()
	logger.Infof("Service context done, serving remaining requests and exiting.")
}
