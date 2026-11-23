package config_test

import (
	"testing"

	"shipshape/internal/web/config"
)

func localConfig(t *testing.T) {
	t.Helper()
	for name, value := range map[string]string{
		"SHIPSHAPE_DEV_LOG_OTP":              "",
		"SHIPSHAPE_LOG_LEVEL":                "info",
		"SHIPSHAPE_DEV":                      "true",
		"SHIPSHAPE_ADMIN_EMAILS":             "dan@example.com",
		"SHIPSHAPE_LISTEN_ADDR":              "",
		"SHIPSHAPE_AUTH_REQUESTS_PER_MINUTE": "",
		"SHIPSHAPE_BACKEND":                  "local-aws",
		"SHIPSHAPE_AWS_ENDPOINT":             "http://localstack:4566",
		"AWS_REGION":                         "us-east-1",
		"SHIPSHAPE_AUTH_TABLE":               "test-auth",
		"SHIPSHAPE_EMAIL_FROM":               "shipshape@example.com",
		"SHIPSHAPE_OTP_KEY":                  "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f",
	} {
		t.Setenv(name, value)
	}
}

func TestLocalAWSConfig(t *testing.T) {
	localConfig(t)
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Backend != "local-aws" || cfg.OTPKey[31] != 31 || cfg.AuthRequestsPerMinute != 30 {
		t.Fatal("incorrect local AWS configuration")
	}
}

func TestLocalAWSConfigFailsClosed(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"SHIPSHAPE_BACKEND", "aws"},
		{"SHIPSHAPE_AWS_ENDPOINT", ""},
		{"SHIPSHAPE_AWS_ENDPOINT", "https://dynamodb.us-east-1.amazonaws.com"},
		{"SHIPSHAPE_AWS_ENDPOINT", "http://localstack.evil.example:4566"},
		{"SHIPSHAPE_AWS_ENDPOINT", "http://user:pass@localhost:4566"},
		{"SHIPSHAPE_AWS_ENDPOINT", "http://localhost:4566?redirect=cloud"},
		{"SHIPSHAPE_AWS_ENDPOINT", "http://localhost:4566/extra"},
		{"AWS_REGION", ""},
		{"SHIPSHAPE_AUTH_TABLE", ""},
		{"SHIPSHAPE_EMAIL_FROM", ""},
		{"SHIPSHAPE_EMAIL_FROM", "not an email"},
		{"SHIPSHAPE_OTP_KEY", ""},
		{"SHIPSHAPE_OTP_KEY", "0011"},
		{"SHIPSHAPE_AUTH_REQUESTS_PER_MINUTE", "0"},
		{"SHIPSHAPE_AUTH_REQUESTS_PER_MINUTE", "1001"},
	} {
		t.Run(tc.name+tc.value, func(t *testing.T) {
			localConfig(t)
			t.Setenv(tc.name, tc.value)
			if _, err := config.Load(); err == nil {
				t.Fatal("unsafe or incomplete config accepted")
			}
		})
	}
}
