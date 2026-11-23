package config_test

import (
	"log/slog"
	"testing"

	"shipshape/internal/web/config"
)

func TestLogLevelConfiguration(t *testing.T) {
	t.Setenv("SHIPSHAPE_BACKEND", "memory")
	t.Setenv("SHIPSHAPE_DEV", "true")
	t.Setenv("SHIPSHAPE_ADMIN_EMAILS", "dan@example.com")
	t.Setenv("SHIPSHAPE_LISTEN_ADDR", "")
	t.Setenv("SHIPSHAPE_AUTH_REQUESTS_PER_MINUTE", "")
	for _, tc := range []struct {
		value string
		want  slog.Level
		valid bool
	}{
		{"", slog.LevelInfo, true},
		{"info", slog.LevelInfo, true},
		{"DEBUG", slog.LevelDebug, true},
		{"warn", slog.LevelWarn, true},
		{"error", slog.LevelError, true},
		{"not-a-level", 0, false},
	} {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv("SHIPSHAPE_LOG_LEVEL", tc.value)
			cfg, err := config.Load()
			if (err == nil) != tc.valid || (tc.valid && cfg.LogLevel != tc.want) {
				t.Fatal("unexpected log-level configuration")
			}
		})
	}
}
