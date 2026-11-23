package cmd

import (
	"context"
	"fmt"
	"log/slog"

	"shipshape/internal/core/iface"
	"shipshape/internal/web/config"
)

// ServiceProvider supplies fully constructed application services for one
// runtime environment. Each implementation wires its own dependencies in
// straight-line code. Do not branch on the backend inside a provider; add a
// provider instead. NewServiceProvider holds the only backend switch.
type ServiceProvider interface {
	GetAuthService() iface.AuthService
}

// NewServiceProvider selects the provider for cfg.Backend. It never falls back
// to another backend: an unreachable dependency is an error, not a downgrade.
func NewServiceProvider(ctx context.Context, cfg config.Config, logger *slog.Logger) (ServiceProvider, error) {
	// Return explicit nil on error: returning a typed nil pointer would produce
	// a non-nil interface value.
	switch cfg.Backend {
	case config.BackendMemory:
		provider, err := NewMemoryServiceProvider(cfg, logger)
		if err != nil {
			return nil, err
		}
		return provider, nil
	case config.BackendLocalAWS:
		provider, err := NewLocalAWSServiceProvider(ctx, cfg, logger)
		if err != nil {
			return nil, err
		}
		return provider, nil
	case config.BackendAWS:
		provider, err := NewAWSServiceProvider(ctx, cfg, logger)
		if err != nil {
			return nil, err
		}
		return provider, nil
	default:
		return nil, fmt.Errorf("unsupported backend %q", cfg.Backend)
	}
}
