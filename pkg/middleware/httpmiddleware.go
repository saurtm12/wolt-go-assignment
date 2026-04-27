package middleware

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"wolt.com/restaurant/opening-hours/pkg/metric"
)

func InstrumentMetricMiddleware(next http.Handler) http.Handler {
	return metric.InstrumentHTTPHandler(next)
}

func NewRouterHandlerWithMetric() chi.Router {
	router := chi.NewRouter()
	router.Handle(metric.DefaultEndPoint, metric.GetMetricsHandler())
	return router
}
