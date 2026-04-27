package app

import (
	"context"

	"wolt.com/restaurant/opening-hours/pkg/logging"
	"wolt.com/restaurant/opening-hours/pkg/runner"
)

const (
	AppName = "restaurant-time-service"
)

type setupFn func(*AppContext) error

func Setup(logger logging.Logger, appContext *AppContext) error {
	setupFns := []setupFn{
		setupLog(logger),
		setupEnvConfig(),
		setupInstrumentHTTPServerMetric(),
		setupHTTPServer(),
		setupHTTPServerRunner(),
	}
	return runSetupFns(setupFns, appContext)
}

func Run(ctx context.Context, appContext *AppContext) error {
	defer runClosers(appContext.Closers)

	return runner.Run(ctx, appContext.Runners...)
}

func SetupAndRun(ctx context.Context, logger logging.Logger, appContext *AppContext, cancelCtxFn context.CancelFunc) error {
	if err := Setup(logger, appContext); err != nil {
		return err
	}

	if err := Run(ctx, appContext); err != nil {
		cancelCtxFn()
		return err
	}

	return nil
}
