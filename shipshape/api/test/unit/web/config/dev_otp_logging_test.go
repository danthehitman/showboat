package config_test

import (
	"testing"

	"shipshape/internal/web/config"
)

func TestLocalOTPLoggingOptIn(t *testing.T) {
	for _, tc := range []struct {
		value       string
		want, valid bool
	}{
		{"", false, true}, {"false", false, true}, {"true", true, true}, {"yes", false, false},
	} {
		t.Run(tc.value, func(t *testing.T) {
			localConfig(t)
			t.Setenv("SHIPSHAPE_DEV_LOG_OTP", tc.value)
			cfg, err := config.Load()
			if (err == nil) != tc.valid || (tc.valid && cfg.DevLogOTP != tc.want) {
				t.Fatal("unexpected development logging configuration")
			}
		})
	}
	localConfig(t)
	t.Setenv("SHIPSHAPE_DEV_LOG_OTP", "true")
	t.Setenv("SHIPSHAPE_DEV", "false")
	if _, err := config.Load(); err == nil {
		t.Fatal("OTP logging enabled without local dev opt-in")
	}
}
