package middleware

import (
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	weberror "shipshape/internal/web/error"
)

// Guard applies response headers and auth-route rate limits.
// Each instance owns its own in-process limiter.
func Guard(authRequestsPerMinute int, logger *slog.Logger) func(http.Handler) http.Handler {
	limiter := &ipLimiter{limits: make(map[string]bucket), maxRequests: authRequestsPerMinute}
	return func(next http.Handler) http.Handler {
		return ErrorHandler(logger, func(w http.ResponseWriter, r *http.Request) error {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
			if (strings.HasPrefix(r.URL.Path, "/auth/") || r.URL.Path == "/api/browser/otp" || r.URL.Path == "/api/browser/session") && !limiter.allow(r.RemoteAddr) {
				return weberror.TooManyRequestsError{}
			}
			next.ServeHTTP(w, r)
			return nil
		})
	}
}

type bucket struct {
	count int
	until time.Time
}

type ipLimiter struct {
	mu          sync.Mutex
	limits      map[string]bucket
	maxRequests int
}

// Bound both request volume and limiter memory. Never trust forwarded IP
// headers from arbitrary clients. A future reverse proxy needs explicit trust.
func (l *ipLimiter) allow(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	for key, b := range l.limits {
		if !now.Before(b.until) {
			delete(l.limits, key)
		}
	}
	b, ok := l.limits[host]
	if !ok {
		if len(l.limits) >= 4096 {
			return false
		}
		b.until = now.Add(time.Minute)
	}
	b.count++
	l.limits[host] = b
	return b.count <= l.maxRequests
}
