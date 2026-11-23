package web_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"shipshape/internal/application/service"
	"shipshape/internal/core/iface"
	"shipshape/internal/infrastructure/memory"
	"shipshape/internal/web"
)

func decodeLogs(t *testing.T, buffer *bytes.Buffer) []map[string]any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(buffer.Bytes()))
	var records []map[string]any
	for {
		var record map[string]any
		err := decoder.Decode(&record)
		if err == io.EOF {
			return records
		}
		if err != nil {
			t.Fatal("invalid JSON log")
		}
		records = append(records, record)
	}
}

func TestAPIRequestLoggingDoesNotRecordCredentials(t *testing.T) {
	var buffer bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buffer, nil))
	sender := &sender{}
	auth := service.NewAuthService(memory.New(), memory.NewUserStore(), sender, []string{"dan@example.com"}, [32]byte{1}, time.Now)
	handler := web.NewHandler(auth, 30, logger)
	token := signIn(t, handler, sender)
	req := httptest.NewRequest("GET", "/api/me?password=query-secret", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Request-ID", "caller-secret")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	status(t, response, 200)
	records := decodeLogs(t, &buffer)
	if len(records) != 3 {
		t.Fatal("missing request completion logs")
	}
	ids := map[string]bool{}
	for _, record := range records {
		id, _ := record["request_id"].(string)
		if id == "" || ids[id] || record["msg"] != "http request" {
			t.Fatal("request IDs/log events are not unique")
		}
		ids[id] = true
		for _, field := range []string{"otp", "email", "token", "body", "headers", "query", "ip", "ua"} {
			if _, exists := record[field]; exists {
				t.Fatal("credential-bearing log field appeared")
			}
		}
	}
	if records[2]["request_id"] != response.Header().Get("X-Request-ID") {
		t.Fatal("response ID does not correlate to log")
	}
	for _, secret := range []string{token, "dan@example.com", "query-secret", "caller-secret"} {
		if strings.Contains(buffer.String(), secret) {
			t.Fatal("auth data leaked into request logs")
		}
	}
}

type dependencyFailure struct {
	iface.AuthService
	err error
}

func (d dependencyFailure) failure() error {
	if d.err != nil {
		return d.err
	}
	return errors.New("dependency-error-secret")
}
func (d dependencyFailure) RequestOTP(context.Context, string) error {
	return d.failure()
}
func (d dependencyFailure) CreateSession(context.Context, string, string) (string, time.Time, error) {
	return "", time.Time{}, d.failure()
}

func TestAuthDependencyErrorsAreSafeAndCorrelated(t *testing.T) {
	for _, tc := range []struct {
		path, body string
		want       int
	}{
		{"/auth/otp", `{"email":"dan@example.com"}`, 202},
		{"/auth/session", `{"email":"dan@example.com","otp":"123456"}`, 500},
	} {
		t.Run(tc.path, func(t *testing.T) {
			var buffer bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&buffer, nil))
			auth := service.NewAuthService(memory.New(), memory.NewUserStore(), &sender{}, []string{"dan@example.com"}, [32]byte{1}, time.Now)
			handler := web.NewHandler(dependencyFailure{AuthService: auth}, 30, logger)
			response := request(handler, "POST", tc.path, tc.body, "")
			status(t, response, tc.want)
			records := decodeLogs(t, &buffer)
			if len(records) != 2 {
				t.Fatal("expected a correlated dependency failure and completion")
			}
			id := response.Header().Get("X-Request-ID")
			for _, record := range records {
				if id == "" || record["request_id"] != id {
					t.Fatal("dependency failure lost request correlation")
				}
			}
			if records[0]["level"] != "ERROR" {
				t.Fatal("dependency failure was not logged")
			}
			for _, secret := range []string{"dependency-error-secret", "dan@example.com"} {
				if strings.Contains(buffer.String(), secret) || strings.Contains(response.Body.String(), secret) {
					t.Fatal("dependency error/request data leaked")
				}
			}
			if tc.want == 202 && response.Body.String() != "{\"message\":\"If the email is authorized, a verification code has been sent.\"}\n" {
				t.Fatal("OTP generic response changed")
			}
		})
	}
}
