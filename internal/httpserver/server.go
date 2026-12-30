// Package httpserver wires the generated API handlers to their implementations.
package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/muraduiurie/boxai/internal/api"
)

// Pinger reports whether a dependency is reachable.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Server implements the generated strict server interface.
type Server struct {
	version string
	db      Pinger
	log     *slog.Logger
}

var _ api.StrictServerInterface = (*Server)(nil)

// New builds the API implementation.
func New(version string, db Pinger, log *slog.Logger) *Server {
	return &Server{version: version, db: db, log: log}
}

// Handler returns the root HTTP handler: the versioned API plus a bare
// liveness probe that has no dependencies.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	strict := api.NewStrictHandler(s, nil)
	api.HandlerFromMuxWithBaseURL(strict, mux, "/api/v1")
	return s.logRequests(mux)
}

// GetHealth reports service and dependency status.
func (s *Server) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	health := api.Health{Status: api.HealthStatusOk, Version: s.version}
	health.Checks.Database = api.CheckStatusOk
	if err := s.db.Ping(ctx); err != nil {
		s.log.WarnContext(ctx, "database ping failed", "error", err)
		health.Status = api.HealthStatusDegraded
		health.Checks.Database = api.CheckStatusUnavailable
		return api.GetHealth503JSONResponse(health), nil
	}
	return api.GetHealth200JSONResponse(health), nil
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if r.URL.Path == "/healthz" {
			return
		}
		s.log.InfoContext(r.Context(), "request",
			"method", r.Method, "path", r.URL.Path,
			"status", rec.status, "duration_ms", time.Since(start).Milliseconds())
	})
}
