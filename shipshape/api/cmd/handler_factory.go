// Package cmd is the composition root shared by the HTTP server and Lambda.
package cmd

import (
	"context"
	"log/slog"
	"net/http"

	"shipshape/internal/core/iface"
	"shipshape/internal/web"
	"shipshape/internal/web/config"
)

// ComposeHandler selects the environment's service provider and builds the
// handler from its services. Both entrypoints call it once per process; cfg must
// come from config.Load, and entrypoints own startup deadlines and lifecycle.
func ComposeHandler(ctx context.Context, cfg config.Config, logger *slog.Logger) (http.Handler, error) {
	provider, err := NewServiceProvider(ctx, cfg, logger)
	if err != nil {
		return nil, err
	}
	return BuildHandler(provider.GetAuthService(), cfg, logger), nil
}

// BuildHandler is pure wiring over service interfaces: no context, no I/O, no
// errors, so tests can supply fakes without any provider.
func BuildHandler(authService iface.AuthService, cfg config.Config, logger *slog.Logger) http.Handler {
	if cfg.BrowserOrigin != "" {
		return web.NewBrowserHandler(authService, cfg.AuthRequestsPerMinute, logger, cfg.BrowserOrigin)
	}
	return web.NewHandler(authService, cfg.AuthRequestsPerMinute, logger)
}
