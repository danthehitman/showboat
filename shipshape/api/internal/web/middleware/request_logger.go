package middleware

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"
	"time"
)

// RequestLogger wraps the entire HTTP chain, including early guard failures.
// It never records raw URLs, bodies, headers, IP addresses, or user agents.
func RequestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := rand.Text()
			requestLog := logger.With("request_id", id)
			state := &requestContext{id: id, logger: requestLog, route: "<unmatched>"}
			r = r.WithContext(context.WithValue(r.Context(), requestContextKey{}, state))
			w.Header().Set("X-Request-ID", id) // Never trust/echo the caller's ID.
			wrapped, response := captureResponse(w)
			start := time.Now()
			completed := false
			defer func() {
				level := slog.LevelInfo
				outcome := "completed"
				status := response.status
				if response.hijacked {
					outcome = "hijacked"
					if !response.committed {
						status = 0
					}
				}
				if !completed {
					outcome = "aborted"
					level = slog.LevelError
					if !response.committed {
						status = 0
					}
				} else if status >= 500 {
					level = slog.LevelError
				} else if state.route == "/healthz" && (r.Method == http.MethodGet || r.Method == http.MethodHead) && status >= 200 && status < 300 {
					level = slog.LevelDebug
				}
				requestLog.LogAttrs(r.Context(), level, "http request",
					slog.String("method", safeMethod(r.Method)),
					slog.String("route", state.route),
					slog.Int("status", status),
					slog.Int64("bytes", response.bytes),
					slog.Float64("dur_ms", float64(time.Since(start).Microseconds())/1000),
					slog.String("outcome", outcome),
				)
			}()
			// Panics still propagate to the server/Lambda runtime. The defer records an
			// abort without logging the panic value or fabricating a successful status.
			next.ServeHTTP(wrapped, r)
			completed = true
		})
	}
}
