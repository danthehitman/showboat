package middleware_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	coreerror "shipshape/internal/core/error"
	weberror "shipshape/internal/web/error"
	"shipshape/internal/web/middleware"
	"shipshape/internal/web/utils"
)

func TestCentralErrorMapping(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"unauthorized", fmt.Errorf("private-wrapper-secret: %w", coreerror.ErrUnauthorized), 401, "authentication required"},
		{"bad request", weberror.BadRequestError{Message: "invalid email"}, 400, "invalid email"},
		{"wrapped pointer", fmt.Errorf("private-wrapper-secret: %w", &weberror.BadRequestError{Message: "invalid email"}), 400, "invalid email"},
		{"unsupported media", weberror.UnsupportedMediaTypeError{Message: "application/json required"}, 415, "application/json required"},
		{"rate limited", weberror.TooManyRequestsError{}, 429, "too many requests"},
		{"unknown", errors.New("dependency-error-secret"), 500, "internal server error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buffer bytes.Buffer
			logger := testLogger(&buffer, slog.LevelInfo)
			handler := middleware.RequestLogger(logger)(middleware.ErrorHandler(logger, func(http.ResponseWriter, *http.Request) error { return tc.err }))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest("GET", "/", nil))
			if response.Code != tc.status || response.Body.String() != fmt.Sprintf("{\"error\":%q}\n", tc.body) {
				t.Fatal("HTTP error contract changed")
			}
			if tc.status == 401 && response.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Fatal("missing auth challenge")
			}
			if tc.status == 429 && response.Header().Get("Retry-After") != "60" {
				t.Fatal("missing retry header")
			}
			id := response.Header().Get("X-Request-ID")
			records := logRecords(t, &buffer)
			for _, record := range records {
				if record["request_id"] != id || id == "" {
					t.Fatal("error and request logs are not correlated")
				}
			}
			if tc.status == 500 && (len(records) != 2 || records[0]["level"] != "ERROR") {
				t.Fatal("internal failure was not logged")
			}
			if tc.status < 500 && len(records) != 1 {
				t.Fatal("expected rejection generated redundant error logs")
			}
			if strings.Contains(buffer.String(), "secret") || strings.Contains(response.Body.String(), "secret") {
				t.Fatal("raw error text leaked")
			}
		})
	}
}

func TestReturnedErrorDoesNotAppendToStartedResponse(t *testing.T) {
	var buffer bytes.Buffer
	logger := testLogger(&buffer, slog.LevelInfo)
	handler := middleware.RequestLogger(logger)(middleware.ErrorHandler(logger, func(w http.ResponseWriter, r *http.Request) error {
		w.WriteHeader(202)
		_, _ = w.Write([]byte("partial-response"))
		return errors.New("private-error-secret")
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest("GET", "/", nil))
	if response.Code != 202 || response.Body.String() != "partial-response" {
		t.Fatal("an error replaced/appended to an already-started response")
	}
	records := logRecords(t, &buffer)
	if len(records) != 2 || records[0]["level"] != "ERROR" || records[1]["bytes"] != float64(len("partial-response")) {
		t.Fatal("partial response failure was not measured/logged")
	}
	if strings.Contains(buffer.String(), "private-error-secret") || strings.Contains(buffer.String(), "partial-response") {
		t.Fatal("private error or response data leaked")
	}
}

type brokenWriter struct{ baseWriter }

func (w *brokenWriter) Write(data []byte) (int, error) {
	n, _ := w.body.Write(data[:2])
	return n, errors.New("write-error-secret")
}

func TestWriteErrorsAreNotHiddenOrDoubleWritten(t *testing.T) {
	var buffer bytes.Buffer
	logger := testLogger(&buffer, slog.LevelInfo)
	writer := &brokenWriter{}
	handler := middleware.RequestLogger(logger)(middleware.ErrorHandler(logger, func(w http.ResponseWriter, r *http.Request) error {
		return utils.WriteJSON(w, 201, map[string]string{"value": "response-secret"})
	}))
	handler.ServeHTTP(writer, httptest.NewRequest("GET", "/", nil))
	records := logRecords(t, &buffer)
	if writer.status != 201 || writer.body.Len() != 2 || len(records) != 2 || records[1]["bytes"] != float64(2) {
		t.Fatal("write failure changed response/accounting")
	}
	if strings.Contains(buffer.String(), "secret") {
		t.Fatal("write error/response text leaked")
	}
}

func TestRateLimitFailuresAreInstrumentedOutsideGuard(t *testing.T) {
	var buffer bytes.Buffer
	logger := testLogger(&buffer, slog.LevelInfo)
	handler := middleware.RequestLogger(logger)(middleware.Guard(1, logger)(http.NotFoundHandler()))
	for range 2 {
		response := httptest.NewRecorder()
		request := httptest.NewRequest("POST", "/auth/path-secret?token=query-secret", nil)
		request.RemoteAddr = "192.0.2.1:1234"
		handler.ServeHTTP(response, request)
		if response.Header().Get("X-Request-ID") == "" {
			t.Fatal("guard rejection lost request ID")
		}
	}
	records := logRecords(t, &buffer)
	if len(records) != 2 || records[1]["status"] != float64(429) || records[1]["route"] != "<unmatched>" {
		t.Fatal("early rejection was not captured")
	}
	if strings.Contains(buffer.String(), "secret") {
		t.Fatal("rate-limited URL was logged")
	}
}

func TestUnsupportedMethodIsNotLoggedVerbatim(t *testing.T) {
	var buffer bytes.Buffer
	logger := testLogger(&buffer, slog.LevelInfo)
	handler := middleware.RequestLogger(logger)(http.NotFoundHandler())
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("method-secret", "/", nil))
	records := logRecords(t, &buffer)
	if len(records) != 1 || records[0]["method"] != "OTHER" || strings.Contains(buffer.String(), "method-secret") {
		t.Fatal("untrusted method token leaked")
	}
}

func TestDecodeErrorsAreReturnedBeforeWriting(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	request := httptest.NewRequest("POST", "/", strings.NewReader(`{"password-secret":"value-secret"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	var input struct {
		Email string `json:"email"`
	}
	err := utils.DecodeJSON(response, request, &input)
	if err == nil || response.Body.Len() != 0 {
		t.Fatal("decoder must return errors, not write responses")
	}
	if strings.Contains(err.Error(), "secret") {
		t.Fatal("decoder exposed an unknown field/value")
	}
	handler := middleware.ErrorHandler(logger, func(http.ResponseWriter, *http.Request) error { return err })
	handler.ServeHTTP(response, request.WithContext(context.Background()))
	if response.Code != 400 || response.Body.String() != "{\"error\":\"invalid JSON body\"}\n" {
		t.Fatal("decode error was not centrally mapped")
	}
}
