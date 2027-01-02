package httpserver

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics holds the Prometheus instruments of the API. A nil *Metrics records
// nothing, so tests and tools can leave it out.
//
// Labels are fixed, small sets (route patterns, enum values). Nothing a visitor
// types, and nothing that identifies one, is ever used as a label.
type Metrics struct {
	registry      *prometheus.Registry
	requests      *prometheus.CounterVec
	duration      *prometheus.HistogramVec
	landingEvents *prometheus.CounterVec
	alertRequests *prometheus.CounterVec
}

// NewMetrics builds the instruments on their own registry, together with the
// standard Go runtime and process collectors.
func NewMetrics() *Metrics {
	m := &Metrics{
		registry: prometheus.NewRegistry(),
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "sparmetric_http_requests_total",
			Help: "HTTP requests handled by the API, by route pattern, method and status code.",
		}, []string{"route", "method", "status"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "sparmetric_http_request_duration_seconds",
			Help:    "Time to handle an HTTP request, by route pattern.",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		}, []string{"route"}),
		landingEvents: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "sparmetric_landing_events_total",
			Help: "Anonymous landing page events (landing_view is one per browser session), by page language and release.",
		}, []string{"event", "locale", "release"}),
		alertRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "sparmetric_opening_alert_requests_total",
			Help: "Opening-alert form submissions, by contact channel, page language and result. \"registered\" includes repeats of a contact already stored.",
		}, []string{"channel", "locale", "result"}),
	}
	m.registry.MustRegister(m.requests, m.duration, m.landingEvents, m.alertRequests,
		collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	return m
}

// Handler serves the metrics in the Prometheus text format. It is mounted on
// its own listener, never on the public API port.
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

func (m *Metrics) observeRequest(route, method string, status int, took time.Duration) {
	if m == nil {
		return
	}
	if route == "" {
		// No route matched, or the request was turned away before routing.
		// One fixed value keeps arbitrary paths out of the label.
		route = "unmatched"
	}
	m.requests.WithLabelValues(route, method, strconv.Itoa(status)).Inc()
	m.duration.WithLabelValues(route).Observe(took.Seconds())
}

func (m *Metrics) countLandingEvent(event, locale, release string) {
	if m == nil {
		return
	}
	m.landingEvents.WithLabelValues(event, locale, release).Inc()
}

func (m *Metrics) countAlertRequest(channel, locale, result string) {
	if m == nil {
		return
	}
	m.alertRequests.WithLabelValues(channel, locale, result).Inc()
}
