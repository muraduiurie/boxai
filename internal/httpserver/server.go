// Package httpserver wires the generated API handlers to their implementations.
package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/muraduiurie/boxai/internal/api"
	"github.com/muraduiurie/boxai/internal/landing"
)

// Pinger reports whether a dependency is reachable.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Landing is the part of the landing module the HTTP layer needs.
type Landing interface {
	RegisterOpeningAlert(ctx context.Context, c landing.Contact, locale, source string) error
	RecordEvent(ctx context.Context, name, locale, release, source string) error
}

// Options configures the HTTP server.
type Options struct {
	Version string
	DB      Pinger
	Landing Landing
	Log     *slog.Logger
	// PublicLimiter throttles the unauthenticated write endpoints. Nil disables it.
	PublicLimiter *IPLimiter
}

// Server implements the generated strict server interface.
type Server struct {
	version string
	db      Pinger
	landing Landing
	log     *slog.Logger
	limiter *IPLimiter
}

var _ api.StrictServerInterface = (*Server)(nil)

// New builds the API implementation.
func New(o Options) *Server {
	return &Server{version: o.Version, db: o.DB, landing: o.Landing, log: o.Log, limiter: o.PublicLimiter}
}

// Handler returns the root HTTP handler: the versioned API plus a bare
// liveness probe that has no dependencies.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	strict := api.NewStrictHandlerWithOptions(s, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, _ error) {
			http.Error(w, "invalid request body", http.StatusBadRequest)
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			// Internal details go to the log, never to the client.
			s.log.ErrorContext(r.Context(), "request failed", "path", r.URL.Path, "error", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
		},
	})
	api.HandlerFromMuxWithBaseURL(strict, mux, "/api/v1")
	return s.logRequests(s.limitPublicWrites(limitBody(mux)))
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

// CreateOpeningAlert stores a request for one SMS or one email when sign-ups
// open. A repeat of an already registered contact gets the same answer as a
// new one.
func (s *Server) CreateOpeningAlert(ctx context.Context, req api.CreateOpeningAlertRequestObject) (api.CreateOpeningAlertResponseObject, error) {
	invalidContact := api.CreateOpeningAlert422JSONResponse{Code: api.InvalidContact, Message: "Send a phone number or an email address, and a supported locale."}
	if req.Body == nil || !req.Body.Locale.Valid() {
		return invalidContact, nil
	}
	var contact landing.Contact
	if req.Body.Phone != nil {
		contact.Phone = *req.Body.Phone
	}
	if req.Body.Email != nil {
		contact.Email = *req.Body.Email
	}
	source := ""
	if req.Body.Source != nil {
		source = *req.Body.Source
	}
	err := s.landing.RegisterOpeningAlert(ctx, contact, string(req.Body.Locale), source)
	switch {
	case errors.Is(err, landing.ErrInvalidPhone):
		return api.CreateOpeningAlert422JSONResponse{Code: api.InvalidPhone, Message: "The phone number is not valid."}, nil
	case errors.Is(err, landing.ErrInvalidEmail):
		return api.CreateOpeningAlert422JSONResponse{Code: api.InvalidEmail, Message: "The email address is not valid."}, nil
	case errors.Is(err, landing.ErrInvalidContact):
		return invalidContact, nil
	case err != nil:
		return nil, err
	}
	return api.CreateOpeningAlert200JSONResponse{Status: api.Registered}, nil
}

// RecordLandingEvent counts an anonymous landing page event.
func (s *Server) RecordLandingEvent(ctx context.Context, req api.RecordLandingEventRequestObject) (api.RecordLandingEventResponseObject, error) {
	b := req.Body
	if b == nil || !b.Event.Valid() || !b.Locale.Valid() || !b.Release.Valid() {
		// Unknown values are dropped silently; analytics must never break the page.
		return api.RecordLandingEvent204Response{}, nil
	}
	source := ""
	if b.Source != nil {
		source = *b.Source
	}
	if err := s.landing.RecordEvent(ctx, string(b.Event), string(b.Locale), string(b.Release), source); err != nil {
		s.log.WarnContext(ctx, "landing event not recorded", "error", err)
	}
	return api.RecordLandingEvent204Response{}, nil
}

// limitBody caps request bodies; every endpoint takes small JSON documents.
func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		next.ServeHTTP(w, r)
	})
}

// limitPublicWrites throttles unauthenticated POSTs per client address.
func (s *Server) limitPublicWrites(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.limiter != nil && r.Method == http.MethodPost && !s.limiter.Allow(r) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "60")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"code":"rate_limited","message":"Too many requests. Try again in a minute."}` + "\n"))
			return
		}
		next.ServeHTTP(w, r)
	})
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
