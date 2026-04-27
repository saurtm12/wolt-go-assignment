package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"wolt.com/restaurant/opening-hours/pkg/logging"
	"wolt.com/restaurant/opening-hours/service/restaurant-time-service/internal/app"
)

func main() {
	logger := logging.GetLoggerFromEnv(app.AppName)
	ctx, cancelCtxFn := context.WithCancel(context.Background())

	appCtx := &app.AppContext{}

	go func() {
		err := app.SetupAndRun(ctx, logger, appCtx, cancelCtxFn)
		if err != nil {
			logger.Fatalf("Service failed to setup: %s", err)
		}
	}()
	waitForSignal(ctx, cancelCtxFn, logger)
	logger.Infof("Service exited successfully")
}

func waitForSignal(ctx context.Context, cancel context.CancelFunc, logger logging.Logger) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	select {
	case <-signals:
		logger.Infof("Receive exit signal, exitting gracefully")
	case <-ctx.Done():
		logger.Infof("Service context done, serving remaining requests and exiting.")
	}
}
