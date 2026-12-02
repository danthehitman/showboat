//go:build functional

// Package functional_test tests a running API through its public HTTP contract.
// It does not import application internals or bypass authentication policies.
package functional_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

type apiClient struct {
	baseURL string
	http    *http.Client
}

func newClient(t *testing.T) *apiClient {
	t.Helper()
	raw := os.Getenv("SHIPSHAPE_FT_URL")
	if raw == "" {
		t.Fatal("SHIPSHAPE_FT_URL is required; use make functional-tests")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		t.Fatal("SHIPSHAPE_FT_URL must be an HTTP(S) base URL without credentials, query, or fragment")
	}
	return &apiClient{
		baseURL: strings.TrimRight(raw, "/"),
		http:    &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
}

func (a *apiClient) call(t *testing.T, method, path, body string, headers map[string]string, want int) ([]byte, http.Header) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, a.baseURL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	res, err := a.http.Do(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, path, err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 64*1024))
	if err != nil {
		t.Fatal(err)
	}
	// Do not include response bodies or credentials in failure output.
	if res.StatusCode != want {
		t.Fatalf("%s %s: got %d, want %d", method, path, res.StatusCode, want)
	}
	if res.Header.Get("X-Request-ID") == "" {
		t.Fatal("missing server-generated request ID")
	}
	if res.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("missing no-store response header")
	}
	if res.Header.Get("Set-Cookie") != "" && !strings.HasPrefix(path, "/api/browser/") {
		t.Fatal("bearer API unexpectedly set a cookie")
	}
	return data, res.Header
}

func TestHealth(t *testing.T) {
	a := newClient(t)
	body, _ := a.call(t, "GET", "/healthz", "", nil, 200)
	var health struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(body, &health); err != nil {
		t.Fatal(err)
	}
	if health.Status != "ok" {
		t.Fatal("API is not healthy")
	}
}

func TestProtectedRoutes(t *testing.T) {
	a := newClient(t)
	for _, tc := range []struct {
		name, method, path string
		headers            map[string]string
	}{
		{"anonymous identity", "GET", "/api/me", nil},
		{"forged bearer", "GET", "/api/me", map[string]string{"Authorization": "Bearer forged"}},
		{"wrong scheme", "GET", "/api/me", map[string]string{"Authorization": "Basic forged"}},
		{"cookie ignored", "GET", "/api/me", map[string]string{"Cookie": "shipshape_session=forged"}},
		{"query ignored", "GET", "/api/me?access_token=forged", nil},
		{"anonymous logout", "DELETE", "/auth/session", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, headers := a.call(t, tc.method, tc.path, "", tc.headers, 401)
			if headers.Get("WWW-Authenticate") != "Bearer" {
				t.Fatal("missing bearer challenge")
			}
		})
	}
}

func TestStrictJSON(t *testing.T) {
	a := newClient(t)
	for _, tc := range []struct {
		name, body, contentType string
		want                    int
	}{
		{"missing content type", `{"email":"unknown@example.com"}`, "", 415},
		{"malformed JSON", `{"email":`, "application/json", 400},
		{"unknown field", `{"email":"unknown@example.com","extra":true}`, "application/json", 400},
		{"multiple objects", `{"email":"unknown@example.com"} {}`, "application/json", 400},
		{"invalid email", `{"email":"invalid"}`, "application/json", 400},
		{"oversized body", `{"email":"` + strings.Repeat("a", 5000) + `"}`, "application/json", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a.call(t, "POST", "/auth/otp", tc.body, map[string]string{"Content-Type": tc.contentType}, tc.want)
		})
	}
}

func TestOTPResponseDoesNotRevealAllowlist(t *testing.T) {
	a := newClient(t)
	headers := map[string]string{"Content-Type": "application/json"}
	// This address is explicitly configured by compose.ft.yaml. Its code is sent
	// through SES to the local emulator, never read from application logs.
	allowed, _ := a.call(t, "POST", "/auth/otp", `{"email":"ft-admin@example.com"}`, headers, 202)
	denied, _ := a.call(t, "POST", "/auth/otp", `{"email":"unknown@example.com"}`, headers, 202)
	if !bytes.Equal(allowed, denied) {
		t.Fatal("OTP response reveals allowlist membership")
	}
	var response struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(allowed, &response); err != nil {
		t.Fatal(err)
	}
	if response.Message == "" {
		t.Fatal("missing generic response message")
	}
}

func TestSessionValidation(t *testing.T) {
	a := newClient(t)
	headers := map[string]string{"Content-Type": "application/json"}
	a.call(t, "POST", "/auth/session", `{"email":"unknown@example.com","otp":"123456"}`, headers, 401)
	a.call(t, "POST", "/auth/session", `{"email":"unknown@example.com","otp":"abc123"}`, headers, 400)
}
