package metric

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoggingStatusCodeResponseWriterCapturesStatusAndLength(t *testing.T) {
	rec := httptest.NewRecorder()
	lrw := &loggingStatusCodeResponseWriter{ResponseWriter: rec, statusCode: http.StatusOK}

	lrw.WriteHeader(http.StatusAccepted)
	n, err := lrw.Write([]byte("hello"))
	if err != nil {
		t.Fatalf("unexpected write error: %v", err)
	}
	if n != 5 {
		t.Fatalf("expected 5 bytes written, got %d", n)
	}
	if lrw.statusCode != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, lrw.statusCode)
	}
	if lrw.length != 5 {
		t.Fatalf("expected tracked length 5, got %d", lrw.length)
	}
}

func TestInstrumentHTTPHandlerResponds(t *testing.T) {
	base := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	handler := InstrumentHTTPHandler(base)

	req := httptest.NewRequest(http.MethodGet, "/instrumented", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", rec.Code)
	}
}
