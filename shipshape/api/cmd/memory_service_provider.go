package cmd

import (
	"crypto/rand"
	"log/slog"
	"time"

	"shipshape/internal/application/service"
	"shipshape/internal/core/iface"
	"shipshape/internal/infrastructure/email"
	"shipshape/internal/infrastructure/memory"
	"shipshape/internal/web/config"
)

// MemoryServiceProvider is the lightweight local environment: in-process
// storage and a sender that logs codes. State and the OTP key vanish on restart.
type MemoryServiceProvider struct {
	authService iface.AuthService
}

func NewMemoryServiceProvider(cfg config.Config, logger *slog.Logger) (*MemoryServiceProvider, error) {
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return nil, err
	}
	logger.Warn("LOCAL MEMORY DEVELOPMENT: OTPs are logged; auth state is lost on restart")
	authService := service.NewAuthService(memory.New(), memory.NewUserStore(), email.DevSender{Logger: logger}, cfg.AdminEmails, key, time.Now)
	return &MemoryServiceProvider{authService: authService}, nil
}

func (p *MemoryServiceProvider) GetAuthService() iface.AuthService {
	return p.authService
}

var _ ServiceProvider = (*MemoryServiceProvider)(nil)
