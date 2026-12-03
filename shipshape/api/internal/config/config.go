// Package config validates runtime settings before dependencies are constructed.
package config

import (
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Backend selects the runtime environment. Each value has its own service
// provider in cmd/; do not add per-dependency backend flags.
const (
	BackendMemory   = "memory"
	BackendLocalAWS = "local-aws"
	BackendAWS      = "aws"
)

type Config struct {
	ListenAddress         string
	AdminEmails           []string
	Backend               string
	AWSEndpoint           string
	AWSRegion             string
	AuthTable             string
	EmailFrom             string
	SESIdentity           string
	OTPKey                [32]byte
	OTPKeyParameter       string
	AuthRequestsPerMinute int
	LogLevel              slog.Level
	DevLogOTP             bool
	BrowserOrigin         string
}

func Load() (Config, error) {
	backend := os.Getenv("SHIPSHAPE_BACKEND")
	if backend == "" {
		backend = BackendMemory
	}
	if backend != BackendMemory && backend != BackendLocalAWS && backend != BackendAWS {
		return Config{}, fmt.Errorf("SHIPSHAPE_BACKEND must be memory, local-aws, or aws")
	}
	if backend == BackendAWS {
		if os.Getenv("SHIPSHAPE_DEV") != "" && os.Getenv("SHIPSHAPE_DEV") != "false" {
			return Config{}, fmt.Errorf("aws backend cannot enable SHIPSHAPE_DEV")
		}
		if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == "" {
			return Config{}, fmt.Errorf("aws backend requires the Lambda runtime")
		}
		if os.Getenv("AWS_IGNORE_CONFIGURED_ENDPOINT_URLS") != "true" {
			return Config{}, fmt.Errorf("aws backend requires AWS_IGNORE_CONFIGURED_ENDPOINT_URLS=true")
		}
		for _, name := range []string{"SHIPSHAPE_AWS_ENDPOINT", "AWS_ENDPOINT_URL", "AWS_ENDPOINT_URL_DYNAMODB", "AWS_ENDPOINT_URL_SES", "AWS_ENDPOINT_URL_SSM", "SHIPSHAPE_OTP_KEY"} {
			if os.Getenv(name) != "" {
				return Config{}, fmt.Errorf("%s must not be configured for the aws backend", name)
			}
		}
	} else if os.Getenv("SHIPSHAPE_DEV") != "true" {
		return Config{}, fmt.Errorf("only local development is supported for memory/local-aws; set SHIPSHAPE_DEV=true explicitly")
	}
	logOTP := os.Getenv("SHIPSHAPE_DEV_LOG_OTP")
	if logOTP != "" && logOTP != "true" && logOTP != "false" {
		return Config{}, fmt.Errorf("SHIPSHAPE_DEV_LOG_OTP must be true or false")
	}
	if backend == BackendAWS && logOTP == "true" {
		return Config{}, fmt.Errorf("aws backend cannot enable development OTP logging")
	}
	raw := os.Getenv("SHIPSHAPE_ADMIN_EMAILS")
	if strings.TrimSpace(raw) == "" {
		return Config{}, fmt.Errorf("SHIPSHAPE_ADMIN_EMAILS is required")
	}
	emails := strings.Split(raw, ",")
	for i, value := range emails {
		value = strings.ToLower(strings.TrimSpace(value))
		parsed, err := mail.ParseAddress(value)
		if err != nil || parsed.Address != value || len(value) > 254 {
			return Config{}, fmt.Errorf("invalid admin email configuration")
		}
		emails[i] = value
	}
	addr := os.Getenv("SHIPSHAPE_LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	if addr != "127.0.0.1:8080" && addr != "0.0.0.0:8080" {
		return Config{}, fmt.Errorf("SHIPSHAPE_LISTEN_ADDR must be 127.0.0.1:8080 or 0.0.0.0:8080")
	}
	cfg := Config{ListenAddress: addr, AdminEmails: emails, Backend: backend, AuthRequestsPerMinute: 30, LogLevel: slog.LevelInfo, DevLogOTP: logOTP == "true"}
	cfg.BrowserOrigin = os.Getenv("SHIPSHAPE_BROWSER_ORIGIN")
	if cfg.BrowserOrigin != "" {
		origin, err := url.Parse(cfg.BrowserOrigin)
		if err != nil || origin.Scheme != "https" || origin.Hostname() == "" || origin.User != nil || origin.Port() == "443" || cfg.BrowserOrigin != "https://"+origin.Host || strings.ToLower(origin.Host) != origin.Host {
			return Config{}, fmt.Errorf("SHIPSHAPE_BROWSER_ORIGIN must be an exact HTTPS origin without credentials, path, query or fragment")
		}
	}
	switch strings.ToLower(os.Getenv("SHIPSHAPE_LOG_LEVEL")) {
	case "", "info":
	case "debug":
		cfg.LogLevel = slog.LevelDebug
	case "warn":
		cfg.LogLevel = slog.LevelWarn
	case "error":
		cfg.LogLevel = slog.LevelError
	default:
		return Config{}, fmt.Errorf("SHIPSHAPE_LOG_LEVEL must be debug, info, warn, or error")
	}
	if raw := os.Getenv("SHIPSHAPE_AUTH_REQUESTS_PER_MINUTE"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > 1000 {
			return Config{}, fmt.Errorf("SHIPSHAPE_AUTH_REQUESTS_PER_MINUTE must be between 1 and 1000")
		}
		cfg.AuthRequestsPerMinute = limit
	}
	if backend == BackendMemory {
		return cfg, nil
	}
	cfg.AWSRegion = os.Getenv("AWS_REGION")
	cfg.AuthTable = os.Getenv("SHIPSHAPE_AUTH_TABLE")
	cfg.EmailFrom = os.Getenv("SHIPSHAPE_EMAIL_FROM")
	if cfg.AWSRegion == "" || cfg.AuthTable == "" {
		return Config{}, fmt.Errorf("AWS_REGION and SHIPSHAPE_AUTH_TABLE are required for AWS adapters")
	}
	from, err := mail.ParseAddress(cfg.EmailFrom)
	if err != nil || from.Address != cfg.EmailFrom {
		return Config{}, fmt.Errorf("SHIPSHAPE_EMAIL_FROM must be an email address")
	}
	if backend == BackendAWS {
		cfg.SESIdentity = os.Getenv("SHIPSHAPE_SES_IDENTITY")
		domain := cfg.EmailFrom[strings.LastIndex(cfg.EmailFrom, "@")+1:]
		if cfg.SESIdentity != cfg.EmailFrom && cfg.SESIdentity != domain {
			return Config{}, fmt.Errorf("SHIPSHAPE_SES_IDENTITY must match the sender address or its domain")
		}
		cfg.OTPKeyParameter = os.Getenv("SHIPSHAPE_OTP_KEY_PARAMETER")
		if len(cfg.OTPKeyParameter) < 2 || !strings.HasPrefix(cfg.OTPKeyParameter, "/") || strings.ContainsAny(cfg.OTPKeyParameter, " \t\n") {
			return Config{}, fmt.Errorf("SHIPSHAPE_OTP_KEY_PARAMETER must be an absolute SSM parameter name")
		}
		return cfg, nil
	}
	cfg.AWSEndpoint = os.Getenv("SHIPSHAPE_AWS_ENDPOINT")
	endpoint, err := url.Parse(cfg.AWSEndpoint)
	if err != nil || endpoint.Scheme != "http" || endpoint.Port() != "4566" || endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" || (endpoint.Path != "" && endpoint.Path != "/") || (endpoint.Hostname() != "localstack" && endpoint.Hostname() != "localhost" && endpoint.Hostname() != "127.0.0.1") {
		return Config{}, fmt.Errorf("SHIPSHAPE_AWS_ENDPOINT must explicitly target localstack, localhost, or 127.0.0.1 on HTTP port 4566")
	}
	cfg.SESIdentity = cfg.EmailFrom
	key, err := hex.DecodeString(os.Getenv("SHIPSHAPE_OTP_KEY"))
	if err != nil || len(key) != 32 {
		return Config{}, fmt.Errorf("SHIPSHAPE_OTP_KEY must be a 32-byte hex key for persisted OTP state")
	}
	copy(cfg.OTPKey[:], key)
	return cfg, nil
}
