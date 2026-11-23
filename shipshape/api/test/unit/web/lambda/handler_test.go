package lambdahandler_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"

	coreerror "shipshape/internal/core/error"
	"shipshape/internal/core/model"
	"shipshape/internal/web"
	lambdahandler "shipshape/internal/web/lambda"
)

type authStub struct{}

func (authStub) RequestOTP(context.Context, string) error { return nil }
func (authStub) CreateSession(_ context.Context, email, code string) (string, time.Time, error) {
	if email != "dan@example.com" || code != "123456" {
		return "", time.Time{}, coreerror.ErrUnauthorized
	}
	return "fixture-token", time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC), nil
}
func (authStub) Authenticate(_ context.Context, token string) (*model.Principal, error) {
	if token != "fixture-token" {
		return nil, coreerror.ErrUnauthorized
	}
	return &model.Principal{Email: "dan@example.com"}, nil
}
func (authStub) Logout(context.Context, string) error { return nil }

func fixture(t *testing.T, name string) events.APIGatewayV2HTTPRequest {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var event events.APIGatewayV2HTTPRequest
	if err := json.Unmarshal(data, &event); err != nil {
		t.Fatal(err)
	}
	return event
}

func TestSharedRoutesThroughV2Adapter(t *testing.T) {
	handler := web.NewHandler(authStub{}, 30, slog.New(slog.NewTextHandler(io.Discard, nil)))
	invoke := lambdahandler.NewHandler(handler)
	for _, tc := range []struct {
		name  string
		event events.APIGatewayV2HTTPRequest
		want  int
	}{
		{"HTTP API raw path ignores proxy parameter", fixture(t, "http-api-v2"), 200},
		{"Function URL without proxy parameter", fixture(t, "function-url-v2"), 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response, err := invoke(context.Background(), tc.event)
			if err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != tc.want {
				t.Fatalf("got %d, want %d", response.StatusCode, tc.want)
			}
			headers := http.Header{}
			for name, value := range response.Headers {
				headers.Set(name, value)
			}
			if headers.Get("X-Request-ID") == "" || headers.Get("Cache-Control") != "no-store" || headers.Get("Content-Type") != "application/json" || len(response.Cookies) != 0 || response.IsBase64Encoded {
				t.Fatal("incorrect API response conversion")
			}
		})
	}
	event := fixture(t, "function-url-v2")
	event.Headers["authorization"] = "Bearer forged"
	response, err := invoke(context.Background(), event)
	if err != nil || response.StatusCode != 401 {
		t.Fatal("forged bearer token was not rejected")
	}
	if response.Headers["Www-Authenticate"] != "Bearer" {
		t.Fatal("bearer challenge was lost")
	}
}

func TestJSONBodyAndStatusConversion(t *testing.T) {
	invoke := lambdahandler.NewHandler(web.NewHandler(authStub{}, 30, slog.New(slog.NewTextHandler(io.Discard, nil))))
	event := fixture(t, "http-api-v2")
	event.RawPath = "/auth/session"
	event.RequestContext.HTTP.Method = "POST"
	event.Headers["content-type"] = "application/json"
	event.Body = base64.StdEncoding.EncodeToString([]byte(`{"email":"dan@example.com","otp":"123456"}`))
	event.IsBase64Encoded = true
	response, err := invoke(context.Background(), event)
	if err != nil || response.StatusCode != 201 {
		t.Fatal("base64 JSON sign-in failed")
	}
	var session struct {
		Token     string `json:"token"`
		TokenType string `json:"token_type"`
	}
	if err := json.Unmarshal([]byte(response.Body), &session); err != nil || session.Token != "fixture-token" || session.TokenType != "Bearer" {
		t.Fatal("session response changed in conversion")
	}
	event.RawPath = "/auth/session"
	event.RequestContext.HTTP.Method = "DELETE"
	event.Headers["authorization"] = "Bearer fixture-token"
	event.Body = ""
	event.IsBase64Encoded = false
	response, err = invoke(context.Background(), event)
	if err != nil || response.StatusCode != 204 || response.Body != "" {
		t.Fatal("empty logout response changed in conversion")
	}
}

type contextKey struct{}

func TestRequestContextQueryAndBinaryResponse(t *testing.T) {
	event := fixture(t, "function-url-v2")
	event.RawPath = "/projects/a%20b"
	event.RawQueryString = "tag=go&tag=rust&q=a%2Bb"
	event.Body = base64.StdEncoding.EncodeToString([]byte("input"))
	event.IsBase64Encoded = true
	binary := []byte{0xff, 0x00, 0x80}
	called := false
	invoke := lambdahandler.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.URL.Path != "/projects/a b" || r.URL.RawQuery != event.RawQueryString || r.URL.Query().Get("q") != "a+b" || len(r.URL.Query()["tag"]) != 2 {
			t.Error("path or raw query was changed")
		}
		if r.Header.Get("Authorization") != "Bearer fixture-token" || r.Context().Value(contextKey{}) != "invocation" {
			t.Error("header or invocation context was lost")
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != "input" {
			t.Error("body was not decoded")
		}
		if deadline, ok := r.Context().Deadline(); !ok || deadline.IsZero() {
			t.Error("invocation deadline was lost")
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(202)
		_, _ = w.Write(binary)
	}))
	ctx, cancel := context.WithTimeout(context.WithValue(context.Background(), contextKey{}, "invocation"), time.Second)
	defer cancel()
	response, err := invoke(ctx, event)
	if err != nil || !called || response.StatusCode != 202 || !response.IsBase64Encoded {
		t.Fatal("binary response conversion failed")
	}
	decoded, err := base64.StdEncoding.DecodeString(response.Body)
	if err != nil || !bytes.Equal(decoded, binary) {
		t.Fatal("binary response body changed")
	}
}

func TestRejectUnsupportedOrMalformedEvents(t *testing.T) {
	for _, mutate := range []func(*events.APIGatewayV2HTTPRequest){
		func(e *events.APIGatewayV2HTTPRequest) { e.Version = "1.0" },
		func(e *events.APIGatewayV2HTTPRequest) { e.RawPath = "" },
		func(e *events.APIGatewayV2HTTPRequest) { e.RequestContext.HTTP.Method = "" },
		func(e *events.APIGatewayV2HTTPRequest) { e.IsBase64Encoded = true; e.Body = "invalid base64!" },
	} {
		event := fixture(t, "http-api-v2")
		mutate(&event)
		called := false
		invoke := lambdahandler.NewHandler(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
		if _, err := invoke(context.Background(), event); err == nil || called {
			t.Fatal("invalid event reached the HTTP handler")
		}
	}
}
