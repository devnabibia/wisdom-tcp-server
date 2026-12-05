package telemetry

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetricsAndHealthEndpoints(t *testing.T) {
	m := &Metrics{}
	m.Accepted()
	m.Completed()
	m.Rejected()

	for path, want := range map[string]string{
		"/healthz": "ok",
		"/metrics": "wisdom_tcp_connections_accepted_total 1",
	} {
		rec := httptest.NewRecorder()
		m.Handler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("%s: status=%d body=%q", path, rec.Code, rec.Body.String())
		}
	}
}
