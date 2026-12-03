package middleware

import (
	"context"
	"log/slog"
	"strings"
)

type requestContextKey struct{}

type requestContext struct {
	id     string
	logger *slog.Logger
	route  string
}

func RequestID(ctx context.Context) string {
	if state, ok := ctx.Value(requestContextKey{}).(*requestContext); ok {
		return state.id
	}
	return ""
}

// LoggerFromContext includes the server-generated request ID when instrumentation
// is installed; otherwise it returns logger. Callers always pass the logger
// they were constructed with; there is no global default.
func LoggerFromContext(ctx context.Context, logger *slog.Logger) *slog.Logger {
	if state, ok := ctx.Value(requestContextKey{}).(*requestContext); ok {
		return state.logger
	}
	return logger
}

// Only call at an AppHandler boundary. At that point ServeMux has matched an
// actual registered handler. Do not log r.Pattern directly from outside the mux:
// some automatic redirect paths can contain untrusted URL data.
func markRoute(ctx context.Context, pattern string) {
	if pattern == "" {
		return
	}
	if state, ok := ctx.Value(requestContextKey{}).(*requestContext); ok {
		if _, path, found := strings.Cut(pattern, " "); found {
			pattern = path
		}
		state.route = pattern
	}
}

func safeMethod(method string) string {
	switch method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "TRACE", "CONNECT":
		return method
	default:
		return "OTHER"
	}
}
