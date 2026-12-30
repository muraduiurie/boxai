package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/muraduiurie/boxai/internal/api"
)

type fakeDB struct{ err error }

func (f fakeDB) Ping(context.Context) error { return f.err }

func get(t *testing.T, db Pinger, path string) (*http.Response, []byte) {
	t.Helper()
	srv := New("test", db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	res := rec.Result()
	body, _ := io.ReadAll(res.Body)
	return res, body
}

func TestHealthOK(t *testing.T) {
	res, body := get(t, fakeDB{}, "/api/v1/health")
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
	res, body := get(t, fakeDB{err: errors.New("down")}, "/api/v1/health")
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
	res, _ := get(t, fakeDB{err: errors.New("down")}, "/healthz")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
}
