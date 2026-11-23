package config_test

import (
	"strings"
	"testing"

	"shipshape/internal/web/config"
)

func TestListenAddress(t *testing.T) {
	t.Setenv("SHIPSHAPE_LOG_LEVEL", "info")
	t.Setenv("SHIPSHAPE_BACKEND", "memory")
	t.Setenv("SHIPSHAPE_AUTH_REQUESTS_PER_MINUTE", "")
	t.Setenv("SHIPSHAPE_DEV", "true")
	t.Setenv("SHIPSHAPE_ADMIN_EMAILS", "dan@example.com")
	for _, tc := range []struct{ value, want string }{
		{"", "127.0.0.1:8080"},
		{"127.0.0.1:8080", "127.0.0.1:8080"},
		{"0.0.0.0:8080", "0.0.0.0:8080"},
		{"example.com:8080", ""},
	} {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv("SHIPSHAPE_LISTEN_ADDR", tc.value)
			cfg, err := config.Load()
			if cfg.ListenAddress != tc.want || (err != nil) != (tc.want == "") {
				t.Fatalf("listen address = %q, %v", cfg.ListenAddress, err)
			}
		})
	}
}

func TestConfigFailsClosed(t *testing.T) {
	t.Setenv("SHIPSHAPE_LOG_LEVEL", "info")
	t.Setenv("SHIPSHAPE_LISTEN_ADDR", "")
	cases := []struct{ name, dev, emails, want string }{
		{"development not enabled", "", "dan@example.com", "only local development"},
		{"missing allowlist", "true", "", "SHIPSHAPE_ADMIN_EMAILS is required"},
		{"invalid allowlist", "true", "not an email", "invalid admin email"},
		{"empty allowlist member", "true", "dan@example.com,", "invalid admin email"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SHIPSHAPE_DEV", tc.dev)
			t.Setenv("SHIPSHAPE_ADMIN_EMAILS", tc.emails)
			_, err := config.Load()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %s", err, tc.want)
			}
		})
	}
}
