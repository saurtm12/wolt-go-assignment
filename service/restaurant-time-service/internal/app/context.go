package app

import (
	"net/http"

	"wolt.com/restaurant/opening-hours/pkg/logging"
	"wolt.com/restaurant/opening-hours/pkg/runner"
	"wolt.com/restaurant/opening-hours/service/restaurant-time-service/api"
)

type envConfig struct {
	Port uint `envconfig:"PORT" required:"false" default:"8080"`
}

// This define app context
type AppContext struct {
	// Currently just for just in case in future there is a clean up job
	Closers []func()
	Runners []runner.Runnable

	Logger      logging.Logger
	Cfg         *envConfig
	Middlewares []api.MiddlewareFunc
	HTTPServer  *http.Server
}

func NewContext() *AppContext {
	return &AppContext{
		Closers: []func(){},
		Runners: []runner.Runnable{},

		Middlewares: []api.MiddlewareFunc{},
	}
}
