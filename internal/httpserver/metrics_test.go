package httpserver

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetricsCountTrafficWithoutVisitorData(t *testing.T) {
	m := NewMetrics()
	h := New(Options{
		Version: "test", DB: fakeDB{}, Landing: &fakeLanding{}, Metrics: m,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}).Handler()

	do(t, h, http.MethodPost, "/api/v1/landing-events", `{"event":"landing_view","locale":"ru","release":"prelaunch","source":"instagram"}`)
	do(t, h, http.MethodPost, "/api/v1/opening-alerts", `{"phone":"069 123 456","locale":"ro"}`)
	do(t, h, http.MethodPost, "/api/v1/opening-alerts", `{"email":"ion.popescu@example.md","locale":"ru"}`)
	do(t, h, http.MethodPost, "/api/v1/opening-alerts", `{"email":"not-an-address","locale":"ro"}`)
	do(t, h, http.MethodGet, "/some/secret-looking/path?phone=069123456", "")

	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	out := rec.Body.String()

	for _, want := range []string{
		`sparmetric_landing_events_total{event="landing_view",locale="ru",release="prelaunch"} 1`,
		`sparmetric_opening_alert_requests_total{channel="sms",locale="ro",result="registered"} 1`,
		`sparmetric_opening_alert_requests_total{channel="email",locale="ru",result="registered"} 1`,
		`sparmetric_opening_alert_requests_total{channel="email",locale="ro",result="invalid"} 1`,
		`sparmetric_http_requests_total{method="POST",route="POST /api/v1/opening-alerts",status="200"} 2`,
		`sparmetric_http_requests_total{method="GET",route="unmatched",status="404"} 1`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("metrics output lacks %s", want)
		}
	}
	for _, leak := range []string{"069", "37369", "ion.popescu", "not-an-address", "secret-looking", "instagram"} {
		if strings.Contains(out, leak) {
			t.Errorf("metrics output contains visitor data %q", leak)
		}
	}
}
