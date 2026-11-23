package config_test

import (
	"testing"

	"shipshape/internal/web/config"
)

func cloudConfig(t *testing.T) {
	t.Helper()
	for _, name := range []string{"SHIPSHAPE_DEV_LOG_OTP", "SHIPSHAPE_DEV", "SHIPSHAPE_AWS_ENDPOINT", "AWS_ENDPOINT_URL", "AWS_ENDPOINT_URL_DYNAMODB", "AWS_ENDPOINT_URL_SES", "AWS_ENDPOINT_URL_SSM", "SHIPSHAPE_OTP_KEY", "SHIPSHAPE_LISTEN_ADDR", "SHIPSHAPE_AUTH_REQUESTS_PER_MINUTE"} {
		t.Setenv(name, "")
	}
	for name, value := range map[string]string{
		"SHIPSHAPE_LOG_LEVEL":                 "info",
		"SHIPSHAPE_BACKEND":                   "aws",
		"AWS_LAMBDA_FUNCTION_NAME":            "shipshape-dev",
		"AWS_IGNORE_CONFIGURED_ENDPOINT_URLS": "true",
		"AWS_REGION":                          "us-east-1",
		"SHIPSHAPE_ADMIN_EMAILS":              "dan@example.com",
		"SHIPSHAPE_AUTH_TABLE":                "shipshape-dev-auth",
		"SHIPSHAPE_EMAIL_FROM":                "no-reply@arkcolabs.com",
		"SHIPSHAPE_SES_IDENTITY":              "arkcolabs.com",
		"SHIPSHAPE_OTP_KEY_PARAMETER":         "/showboat/shipshape/dev/otp-hmac-key",
	} {
		t.Setenv(name, value)
	}
}

func TestAWSRuntimeConfig(t *testing.T) {
	cloudConfig(t)
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Backend != "aws" || cfg.SESIdentity != "arkcolabs.com" || cfg.OTPKey != [32]byte{} || cfg.AWSEndpoint != "" {
		t.Fatal("AWS runtime must use a parameter name and standard endpoints, not inline credentials")
	}
}

func TestAWSRuntimeFailsClosed(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"SHIPSHAPE_DEV", "true"},
		{"SHIPSHAPE_DEV_LOG_OTP", "true"},
		{"AWS_LAMBDA_FUNCTION_NAME", ""},
		{"AWS_IGNORE_CONFIGURED_ENDPOINT_URLS", ""},
		{"SHIPSHAPE_AWS_ENDPOINT", "http://localstack:4566"},
		{"AWS_ENDPOINT_URL", "http://localhost:4566"},
		{"AWS_ENDPOINT_URL_DYNAMODB", "http://localhost:4566"},
		{"AWS_ENDPOINT_URL_SES", "http://localhost:4566"},
		{"AWS_ENDPOINT_URL_SSM", "http://localhost:4566"},
		{"SHIPSHAPE_OTP_KEY", "not-a-runtime-secret"},
		{"SHIPSHAPE_OTP_KEY_PARAMETER", ""},
		{"SHIPSHAPE_OTP_KEY_PARAMETER", "relative-name"},
		{"SHIPSHAPE_OTP_KEY_PARAMETER", "/"},
		{"SHIPSHAPE_SES_IDENTITY", "another-domain.example"},
		{"AWS_REGION", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cloudConfig(t)
			t.Setenv(tc.name, tc.value)
			if _, err := config.Load(); err == nil {
				t.Fatal("unsafe cloud configuration accepted")
			}
		})
	}
}
