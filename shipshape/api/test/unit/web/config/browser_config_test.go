package config_test

import (
	"testing"

	"shipshape/internal/web/config"
)

func TestBrowserOriginMustBeExactHTTPSOrigin(t *testing.T) {
	t.Setenv("SHIPSHAPE_DEV", "true")
	t.Setenv("SHIPSHAPE_BACKEND", "memory")
	t.Setenv("SHIPSHAPE_ADMIN_EMAILS", "dan@example.com")
	t.Setenv("SHIPSHAPE_LISTEN_ADDR", "")
	t.Setenv("SHIPSHAPE_LOG_LEVEL", "info")
	t.Setenv("SHIPSHAPE_AUTH_REQUESTS_PER_MINUTE", "")
	for _, tc := range []struct {
		origin string
		valid  bool
	}{
		{"", true}, {"https://arkcolabs.com", true}, {"https://localhost:18443", true},
		{"http://localhost:18443", false}, {"https://arkcolabs.com/", false},
		{"https://arkcolabs.com:443", false}, {"https://user@arkcolabs.com", false},
		{"https://arkcolabs.com?x", false}, {"https://arkcolabs.com#x", false},
		{"https://ARKCOLABS.com", false}, {"null", false}, {"https://", false},
	} {
		t.Run(tc.origin, func(t *testing.T) {
			t.Setenv("SHIPSHAPE_BROWSER_ORIGIN", tc.origin)
			cfg, err := config.Load()
			if (err == nil) != tc.valid {
				t.Fatalf("origin validation: %v", err)
			}
			if tc.valid && cfg.BrowserOrigin != tc.origin {
				t.Fatal("origin changed")
			}
		})
	}
}
