// Package config loads runtime configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config is the runtime configuration of the API process.
type Config struct {
	// HTTPAddr is the address the API listens on.
	HTTPAddr string
	// MetricsAddr is the address the Prometheus metrics listen on, separate
	// from the public API port. "off" disables the metrics listener.
	MetricsAddr string
	// DatabaseURL is the PostgreSQL connection string.
	DatabaseURL string
	// ShutdownTimeout bounds graceful shutdown.
	ShutdownTimeout time.Duration
	// ClubSlug identifies the club this deployment serves.
	ClubSlug string
	// TrustForwardedFor makes rate limiting read the client address from
	// X-Forwarded-For. Set only when the API sits behind a trusted proxy.
	TrustForwardedFor bool
}

// Load reads configuration from the environment and fails on missing required values.
func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:        getenv("HTTP_ADDR", ":8080"),
		MetricsAddr:     getenv("METRICS_ADDR", ":9090"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		ShutdownTimeout: 15 * time.Second,
		ClubSlug:        getenv("CLUB_SLUG", "legio"),
	}
	if v := os.Getenv("TRUST_FORWARDED_FOR"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("TRUST_FORWARDED_FOR: %w", err)
		}
		cfg.TrustForwardedFor = b
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if v := os.Getenv("SHUTDOWN_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT: %w", err)
		}
		cfg.ShutdownTimeout = d
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
