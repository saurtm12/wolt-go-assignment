package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"wolt.com/restaurant/opening-hours/pkg/metric"
)

func TestNewRouterHandlerWithMetricExposesEndpoint(t *testing.T) {
	router := NewRouterHandlerWithMetric()
	req := httptest.NewRequest(http.MethodGet, metric.DefaultEndPoint, nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if rec.Body.Len() == 0 {
		t.Fatal("expected metrics body to be non-empty")
	}
}

func TestInstrumentMetricMiddlewarePreservesResponse(t *testing.T) {
	base := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, "ok")
	})
	wrapped := InstrumentMetricMiddleware(base)

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	rec := httptest.NewRecorder()
	wrapped.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rec.Code)
	}
	if rec.Body.String() != "ok" {
		t.Fatalf("unexpected body: %q", rec.Body.String())
	}
}
