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
	mux := http.NewServeMux()
	router.RegisterHealthRoutes(mux, logger)
	router.NewAuthRouter(auth, logger).RegisterRoutes(mux)
	return middleware.RequestLogger(logger)(middleware.Guard(authRequestsPerMinute, logger)(mux))
}
