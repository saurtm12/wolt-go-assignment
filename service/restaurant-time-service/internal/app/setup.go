package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/kelseyhightower/envconfig"
	"wolt.com/restaurant/opening-hours/pkg/logging"
	"wolt.com/restaurant/opening-hours/pkg/middleware"
	"wolt.com/restaurant/opening-hours/pkg/runner"
	"wolt.com/restaurant/opening-hours/service/restaurant-time-service/api"
	"wolt.com/restaurant/opening-hours/service/restaurant-time-service/internal/endpoints"
)

func setupLog(logger logging.Logger) setupFn {
	return func(c *AppContext) error {
		if c.Logger == nil {
			if logger == nil {
				c.Logger = logging.GetLoggerFromEnv(AppName)
				return nil
			} else {
				c.Logger = logger
				return nil
			}
		}
		return nil
	}
}

func setupEnvConfig() setupFn {
	return func(c *AppContext) error {
		if c.Cfg == nil {
			c.Cfg = &envConfig{}
			if err := envconfig.Process("", c.Cfg); err != nil {
				return fmt.Errorf("could not parse config: %w", err)
			}
		}
		return nil
	}
}

func setupInstrumentHTTPServerMetric() setupFn {
	return func(c *AppContext) error {
		c.Middlewares = append(c.Middlewares, middleware.InstrumentMetricMiddleware)
		return nil
	}
}

func setupHTTPServer() setupFn {
	return func(c *AppContext) error {
		if c.HTTPServer == nil {
			appHandler := api.HandlerWithOptions(
				&endpoints.Server{Logger: c.Logger},
				api.ChiServerOptions{
					Middlewares: c.Middlewares,
					BaseRouter:  middleware.NewRouterHandlerWithMetric(),
				})
			c.HTTPServer = &http.Server{
				Addr:    fmt.Sprintf("0.0.0.0:%d", c.Cfg.Port),
				Handler: appHandler,
			}
		}
		return nil
	}
}

func setupHTTPServerRunner() setupFn {
	return func(c *AppContext) error {
		c.Runners = append(c.Runners, runner.NewFnRunner(func() error {
			c.Logger.Infof("Starting server at %s", c.HTTPServer.Addr)
			err := c.HTTPServer.ListenAndServe()
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				c.Logger.Fatalf("Server closed with error %s", err)
				return err
			}
			return nil
		}, func() error {
			c.Logger.Debugf("shutting down server")
			err := c.HTTPServer.Shutdown(context.Background())
			if err != nil {
				return fmt.Errorf("could not close server gracefully: %w", err)
			}
			c.Logger.Infof("Server closed gracefully")
			return nil
		}))
		return nil
	}
}
