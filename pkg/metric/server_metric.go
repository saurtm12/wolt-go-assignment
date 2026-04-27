package metric

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	DefaultEndPoint                = "/application/prometheus"
	metricHTTPActiveRequestsName   = "http_server_active_requests_count"
	metricHTTPRequestsDurationName = "http_server_requests_duration_seconds"
	metricHTTPResponsesSizeName    = "http_server_responses_size_bytes"
	metricHTTPRequestsSizeName     = "http_server_requests_size_bytes"
)

var (
	gauge = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: metricHTTPActiveRequestsName,
		Help: "Count of http requests currently being served by method and URI.",
	}, []string{"method", "uri"})
	obs = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Name: metricHTTPRequestsDurationName,
			Help: "Total time and count of http requests by status code, " +
				"method and URI in seconds.",
		},
		[]string{"status", "method", "uri"},
	)
	obsResponseSize = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Name: metricHTTPResponsesSizeName,
			Help: "Total size and count of http responses by status code, " +
				"method and URI in bytes.",
		},
		[]string{"status", "method", "uri"},
	)
	obsRequestSize = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Name: metricHTTPRequestsSizeName,
			Help: "Total size and count of http requests by status code, " +
				"method and URI in bytes.",
		},
		[]string{"status", "method", "uri"},
	)
)

// package when it is initialized
func init() {
	prometheus.MustRegister(gauge, obs, obsResponseSize, obsRequestSize)
}

func GetMetricsHandler() http.Handler {
	return promhttp.Handler()
}

type loggingStatusCodeResponseWriter struct {
	http.ResponseWriter
	statusCode int
	length     int64
}

func (lrw *loggingStatusCodeResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

func (lrw *loggingStatusCodeResponseWriter) Write(b []byte) (n int, err error) {
	n, err = lrw.ResponseWriter.Write(b)
	lrw.length += int64(n)
	return
}

func InstrumentHTTPHandler(handler http.Handler) http.Handler {
	handler = instrumentHTTPHandlerInFlight(gauge, handler)
	handler = instrumentHTTPHandlerDuration(obs, handler)
	handler = instrumentHTTPHandlerResponseSize(obsResponseSize, handler)
	handler = instrumentHTTPHandlerRequestSize(obsRequestSize, handler)
	return handler
}

func instrumentHTTPHandlerInFlight(gauge *prometheus.GaugeVec, next http.Handler) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g := gauge.WithLabelValues(r.Method, r.URL.Path)
		g.Inc()
		defer g.Dec()
		next.ServeHTTP(w, r)
	})
}

func instrumentHTTPHandlerDuration(obs prometheus.ObserverVec,
	next http.Handler) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 200 is the default code if w.WriteHeader() isn't called explicitly
		now := time.Now()
		lrw := &loggingStatusCodeResponseWriter{w, 200, 0}
		next.ServeHTTP(lrw, r)
		obs.WithLabelValues(strconv.Itoa(lrw.statusCode), r.Method, r.URL.Path).Observe(
			time.Since(now).Seconds())
	})
}

func instrumentHTTPHandlerResponseSize(obs prometheus.ObserverVec, next http.Handler) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lrw := &loggingStatusCodeResponseWriter{w, 200, 0}
		next.ServeHTTP(lrw, r)
		obs.WithLabelValues(strconv.Itoa(lrw.statusCode), r.Method, r.URL.Path).Observe(
			float64(lrw.length))
	})
}

func instrumentHTTPHandlerRequestSize(obs prometheus.ObserverVec,
	next http.Handler) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 200 is the default code if w.WriteHeader() isn't called explicitly
		lrw := &loggingStatusCodeResponseWriter{w, 200, 0}
		next.ServeHTTP(lrw, r)
		var size int64
		if r.ContentLength != -1 {
			// Using Content Length as estimation
			size = r.ContentLength
		}
		obs.WithLabelValues(strconv.Itoa(lrw.statusCode), r.Method, r.URL.Path).Observe(
			float64(size))
	})
}
