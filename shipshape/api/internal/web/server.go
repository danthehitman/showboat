// Package web composes HTTP routers and shared middleware.
package web

import (
	"log/slog"
	"net/http"

	"shipshape/internal/core/iface"
	"shipshape/internal/web/middleware"
	"shipshape/internal/web/router"
)

// NewHandler composes a bearer-only API. It neither sets nor authenticates cookies.
func NewHandler(auth iface.AuthService, authRequestsPerMinute int, logger *slog.Logger) http.Handler {
	return newHandler(auth, authRequestsPerMinute, logger, "")
}

// NewBrowserHandler adds explicit cookie-only routes to the unchanged bearer API.
// origin must be an exact HTTPS origin validated by config.Load.
func NewBrowserHandler(auth iface.AuthService, authRequestsPerMinute int, logger *slog.Logger, origin string) http.Handler {
	return newHandler(auth, authRequestsPerMinute, logger, origin)
}

func newHandler(auth iface.AuthService, authRequestsPerMinute int, logger *slog.Logger, origin string) http.Handler {
	mux := http.NewServeMux()
	router.RegisterHealthRoutes(mux, logger)
	router.NewAuthRouter(auth, logger).RegisterRoutes(mux)
	if origin != "" {
		router.NewBrowserAuthRouter(auth, logger, origin).RegisterRoutes(mux)
	}
	return middleware.RequestLogger(logger)(middleware.Guard(authRequestsPerMinute, logger)(mux))
}
