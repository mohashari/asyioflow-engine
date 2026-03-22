package metrics_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mohashari/asyioflow-engine/internal/metrics"
)

func TestMetricsHandler_ExposesPrometheusFormat(t *testing.T) {
	h := metrics.Handler()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "go_goroutines") {
		t.Error("expected Prometheus metrics output with go_goroutines")
	}
}

func TestMetrics_RecordJobSubmitted_IncrementsCounter(t *testing.T) {
	metrics.RecordJobSubmitted("send-email")
	metrics.RecordJobSubmitted("send-email")

	h := metrics.Handler()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if !strings.Contains(rec.Body.String(), "asyioflow_jobs_submitted_total") {
		t.Error("expected asyioflow_jobs_submitted_total metric to be present")
	}
}
