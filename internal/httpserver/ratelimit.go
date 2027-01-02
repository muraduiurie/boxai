package httpserver

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// IPLimiter is a per-client token bucket kept in memory. It is a first line of
// defence for public forms; with several API replicas each keeps its own
// counts, so the effective limit is per replica.
type IPLimiter struct {
	limit rate.Limit
	burst int
	// trustForwardedFor reads the client address from X-Forwarded-For. Enable
	// only when the API is reachable solely through a proxy that sets it.
	trustForwardedFor bool

	mu      sync.Mutex
	clients map[string]*clientLimiter
	now     func() time.Time
}

type clientLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// maxTrackedClients bounds memory; beyond it idle entries are dropped.
const maxTrackedClients = 50_000

// NewIPLimiter allows perMinute requests per client with the given burst.
func NewIPLimiter(perMinute float64, burst int, trustForwardedFor bool) *IPLimiter {
	return &IPLimiter{
		limit:             rate.Limit(perMinute / 60),
		burst:             burst,
		trustForwardedFor: trustForwardedFor,
		clients:           make(map[string]*clientLimiter),
		now:               time.Now,
	}
}

// Allow reports whether the request's client may proceed.
func (l *IPLimiter) Allow(r *http.Request) bool {
	key := l.clientKey(r)
	now := l.now()

	l.mu.Lock()
	defer l.mu.Unlock()
	c, ok := l.clients[key]
	if !ok {
		if len(l.clients) >= maxTrackedClients {
			l.evictIdle(now)
		}
		c = &clientLimiter{limiter: rate.NewLimiter(l.limit, l.burst)}
		l.clients[key] = c
	}
	c.lastSeen = now
	return c.limiter.AllowN(now, 1)
}

func (l *IPLimiter) evictIdle(now time.Time) {
	for k, c := range l.clients {
		if now.Sub(c.lastSeen) > 10*time.Minute {
			delete(l.clients, k)
		}
	}
	if len(l.clients) >= maxTrackedClients {
		// Still full of active clients: start over rather than grow without bound.
		l.clients = make(map[string]*clientLimiter)
	}
}

func (l *IPLimiter) clientKey(r *http.Request) string {
	if l.trustForwardedFor {
		// The right-most entry is the one appended by our own proxy; entries to
		// its left are supplied by the client and cannot be trusted.
		parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if ip := strings.TrimSpace(parts[len(parts)-1]); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
