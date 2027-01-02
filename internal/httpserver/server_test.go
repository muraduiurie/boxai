package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/muraduiurie/boxai/internal/api"
	"github.com/muraduiurie/boxai/internal/landing"
)

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

type fakeLanding struct {
	alertErr error
	alerts   []string
	events   []string
}

// RegisterOpeningAlert runs the real validation against a store that only
// records, so the HTTP tests cover the same rules as production.
func (f *fakeLanding) RegisterOpeningAlert(ctx context.Context, c landing.Contact, locale, source string) error {
	if f.alertErr != nil {
		return f.alertErr
	}
	return landing.NewService(f, "legio").RegisterOpeningAlert(ctx, c, locale, source)
}

func (f *fakeLanding) SaveOpeningAlert(_ context.Context, a landing.OpeningAlert) error {
	f.alerts = append(f.alerts, a.PhoneE164+a.Email+"|"+a.Locale+"|"+a.Source)
	return nil
}

func (f *fakeLanding) CountEvent(context.Context, landing.Event) error { return nil }

func (f *fakeLanding) RecordEvent(_ context.Context, name, locale, release, source string) error {
	f.events = append(f.events, name+"|"+locale+"|"+release+"|"+source)
	return nil
}

func newServer(db Pinger, l Landing, limiter *IPLimiter) http.Handler {
	return New(Options{
		Version: "test", DB: db, Landing: l, PublicLimiter: limiter,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}).Handler()
}

func do(t *testing.T, h http.Handler, method, path, body string) (*http.Response, []byte) {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, r)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	res := rec.Result()
	out, _ := io.ReadAll(res.Body)
	return res, out
}

func TestHealthOK(t *testing.T) {
	res, body := do(t, newServer(fakeDB{}, &fakeLanding{}, nil), http.MethodGet, "/api/v1/health", "")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
	var h api.Health
	if err := json.Unmarshal(body, &h); err != nil {
		t.Fatal(err)
	}
	if h.Status != api.HealthStatusOk || h.Checks.Database != api.CheckStatusOk || h.Version != "test" {
		t.Errorf("unexpected body: %+v", h)
	}
}

func TestHealthDegradedWhenDatabaseDown(t *testing.T) {
	res, body := do(t, newServer(fakeDB{err: errors.New("down")}, &fakeLanding{}, nil), http.MethodGet, "/api/v1/health", "")
	if res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", res.StatusCode)
	}
	var h api.Health
	if err := json.Unmarshal(body, &h); err != nil {
		t.Fatal(err)
	}
	if h.Status != api.HealthStatusDegraded || h.Checks.Database != api.CheckStatusUnavailable {
		t.Errorf("unexpected body: %+v", h)
	}
}

func TestLivenessIgnoresDatabase(t *testing.T) {
	res, _ := do(t, newServer(fakeDB{err: errors.New("down")}, &fakeLanding{}, nil), http.MethodGet, "/healthz", "")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
}

func TestCreateOpeningAlert(t *testing.T) {
	l := &fakeLanding{}
	h := newServer(fakeDB{}, l, nil)

	res, body := do(t, h, http.MethodPost, "/api/v1/opening-alerts", `{"phone":"069 123 456","locale":"ro","source":"instagram"}`)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, body %s", res.StatusCode, body)
	}
	var out api.OpeningAlert
	if err := json.Unmarshal(body, &out); err != nil || out.Status != api.Registered {
		t.Fatalf("unexpected body %s (%v)", body, err)
	}
	if len(l.alerts) != 1 || l.alerts[0] != "+37369123456|ro|instagram" {
		t.Errorf("alerts = %v", l.alerts)
	}
}

func TestCreateOpeningAlertWithEmail(t *testing.T) {
	l := &fakeLanding{}
	res, body := do(t, newServer(fakeDB{}, l, nil), http.MethodPost, "/api/v1/opening-alerts", `{"email":" Ion.Popescu@Example.MD ","locale":"ru"}`)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, body %s", res.StatusCode, body)
	}
	if len(l.alerts) != 1 || l.alerts[0] != "ion.popescu@example.md|ru|" {
		t.Errorf("alerts = %v", l.alerts)
	}
}

func TestCreateOpeningAlertRejections(t *testing.T) {
	cases := map[string]struct {
		body string
		want int
		code string
	}{
		"invalid phone":   {`{"phone":"12","locale":"ro"}`, http.StatusUnprocessableEntity, "invalid_phone"},
		"invalid email":   {`{"email":"ion@example","locale":"ro"}`, http.StatusUnprocessableEntity, "invalid_email"},
		"phone and email": {`{"phone":"069 123 456","email":"ion@example.md","locale":"ro"}`, http.StatusUnprocessableEntity, "invalid_contact"},
		"no contact":      {`{"locale":"ro"}`, http.StatusUnprocessableEntity, "invalid_contact"},
		"unknown locale":  {`{"phone":"069 123 456","locale":"de"}`, http.StatusUnprocessableEntity, "invalid_contact"},
		"malformed json":  {`{"phone":`, http.StatusBadRequest, ""},
		"oversized body":  {`{"phone":"` + strings.Repeat("1", 20<<10) + `","locale":"ro"}`, http.StatusBadRequest, ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			l := &fakeLanding{}
			res, body := do(t, newServer(fakeDB{}, l, nil), http.MethodPost, "/api/v1/opening-alerts", tc.body)
			if res.StatusCode != tc.want {
				t.Fatalf("status = %d, want %d (body %s)", res.StatusCode, tc.want, body)
			}
			if tc.code != "" && !strings.Contains(string(body), `"code":"`+tc.code+`"`) {
				t.Errorf("body %s, want code %s", body, tc.code)
			}
			if len(l.alerts) != 0 {
				t.Errorf("stored %v, want nothing", l.alerts)
			}
		})
	}
}

func TestCreateOpeningAlertNeverClaimsSuccessOnStoreFailure(t *testing.T) {
	l := &fakeLanding{alertErr: errors.New("pq: connection refused to 10.0.0.5")}
	res, body := do(t, newServer(fakeDB{}, l, nil), http.MethodPost, "/api/v1/opening-alerts", `{"phone":"069 123 456","locale":"ro"}`)
	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", res.StatusCode)
	}
	if strings.Contains(string(body), "10.0.0.5") || strings.Contains(string(body), "pq:") {
		t.Errorf("internal error leaked to client: %s", body)
	}
}

func TestRecordLandingEvent(t *testing.T) {
	l := &fakeLanding{}
	h := newServer(fakeDB{}, l, nil)
	res, _ := do(t, h, http.MethodPost, "/api/v1/landing-events", `{"event":"landing_view","locale":"ro","release":"prelaunch","source":"fb"}`)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", res.StatusCode)
	}
	// Unknown values are accepted but not counted.
	res, _ = do(t, h, http.MethodPost, "/api/v1/landing-events", `{"event":"phone_typed","locale":"ro","release":"prelaunch"}`)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", res.StatusCode)
	}
	if len(l.events) != 1 || l.events[0] != "landing_view|ro|prelaunch|fb" {
		t.Errorf("events = %v", l.events)
	}
}

func TestPublicWritesAreRateLimitedPerClient(t *testing.T) {
	l := &fakeLanding{}
	h := newServer(fakeDB{}, l, NewIPLimiter(1, 2, false))
	body := `{"phone":"069 123 456","locale":"ro"}`
	var codes []int
	for range 3 {
		res, _ := do(t, h, http.MethodPost, "/api/v1/opening-alerts", body)
		codes = append(codes, res.StatusCode)
	}
	if codes[0] != 200 || codes[1] != 200 || codes[2] != http.StatusTooManyRequests {
		t.Fatalf("codes = %v, want [200 200 429]", codes)
	}
	// Reads are never limited.
	if res, _ := do(t, h, http.MethodGet, "/api/v1/health", ""); res.StatusCode != 200 {
		t.Errorf("health status = %d after limit", res.StatusCode)
	}
	// A different client is unaffected.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/opening-alerts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "203.0.113.9:1234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("other client status = %d, want 200", rec.Code)
	}
}

func TestForwardedForUsesProxyAppendedAddress(t *testing.T) {
	l := NewIPLimiter(1, 1, true)
	req := func(xff string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		r.Header.Set("X-Forwarded-For", xff)
		return r
	}
	if !l.Allow(req("1.1.1.1, 198.51.100.7")) {
		t.Fatal("first request should pass")
	}
	// Changing the client-supplied left part must not dodge the limit.
	if l.Allow(req("2.2.2.2, 198.51.100.7")) {
		t.Fatal("spoofed X-Forwarded-For prefix bypassed the limit")
	}
}
