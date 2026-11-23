package web_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"shipshape/internal/application/service"
	"shipshape/internal/infrastructure/memory"
	"shipshape/internal/web"
	"shipshape/internal/web/dto"
)

type sender struct{ code string }

func (s *sender) SendOTP(_ context.Context, _, code string, _ time.Time) error {
	s.code = code
	return nil
}

func setup() (http.Handler, *sender) {
	s := &sender{}
	a := service.NewAuthService(memory.New(), memory.NewUserStore(), s, []string{"dan@example.com"}, [32]byte{1}, time.Now)
	return web.NewHandler(a, 30, slog.New(slog.NewTextHandler(io.Discard, nil))), s
}
func request(h http.Handler, method, path, body, authorization string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr = "127.0.0.1:12345"
	r.Header.Set("Content-Type", "application/json")
	if authorization != "" {
		r.Header.Set("Authorization", authorization)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func status(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("status %d, want %d", w.Code, want)
	}
}
func signIn(t *testing.T, h http.Handler, s *sender) string {
	t.Helper()
	status(t, request(h, "POST", "/auth/otp", `{"email":"dan@example.com"}`, ""), 202)
	body, _ := json.Marshal(map[string]string{"email": "dan@example.com", "otp": s.code})
	w := request(h, "POST", "/auth/session", string(body), "")
	status(t, w, 201)
	var session dto.SessionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	if len(session.Token) != 43 || session.TokenType != "Bearer" || !session.ExpiresAt.After(time.Now()) {
		t.Fatal("invalid session response")
	}
	if w.Header().Get("Set-Cookie") != "" {
		t.Fatal("bearer sign-in must not set cookies")
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing credential cache protection")
	}
	return session.Token
}

func TestHealthEndpoint(t *testing.T) {
	h, _ := setup()
	w := request(h, "GET", "/healthz", "", "")
	status(t, w, http.StatusOK)
	var health dto.HealthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health.Status != "ok" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("invalid health response")
	}
	status(t, request(h, "POST", "/healthz", "", ""), http.StatusMethodNotAllowed)
}

func TestHTTPAuthenticationLifecycle(t *testing.T) {
	h, s := setup()
	w := request(h, "GET", "/api/me", "", "")
	status(t, w, 401)
	if w.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Fatal("missing bearer challenge")
	}
	token := signIn(t, h, s)
	w = request(h, "GET", "/api/me", "", "Bearer "+token)
	status(t, w, 200)
	if w.Body.String() != "{\"email\":\"dan@example.com\"}\n" {
		t.Fatal("invalid identity response")
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing cache protection")
	}
	// A failed unauthenticated logout must not revoke the real session.
	status(t, request(h, "DELETE", "/auth/session", "", ""), 401)
	status(t, request(h, "GET", "/api/me", "", "bearer "+token), 200)
	w = request(h, "DELETE", "/auth/session", "", "Bearer "+token)
	status(t, w, 204)
	if w.Header().Get("Set-Cookie") != "" {
		t.Fatal("logout must not set cookies")
	}
	status(t, request(h, "GET", "/api/me", "", "Bearer "+token), 401)
}

func TestOnlyAuthorizationHeaderAuthenticates(t *testing.T) {
	h, s := setup()
	token := signIn(t, h, s)
	for _, authorization := range []string{"Basic " + token, "Bearer", "Bearer " + token + " extra", "Bearer forged"} {
		status(t, request(h, "GET", "/api/me", "", authorization), 401)
	}
	// A valid token in another transport must never act as ambient authentication.
	for _, path := range []string{"/api/me", "/api/me?token=" + token, "/api/me?access_token=" + token} {
		r := httptest.NewRequest("GET", path, nil)
		r.AddCookie(&http.Cookie{Name: "shipshape_session", Value: token})
		r.AddCookie(&http.Cookie{Name: "__Host-shipshape_session", Value: token})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		status(t, w, 401)
	}
	r := httptest.NewRequest("DELETE", "/auth/session", nil)
	r.AddCookie(&http.Cookie{Name: "shipshape_session", Value: token})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	status(t, w, 401)
	status(t, request(h, "GET", "/api/me", "", "Bearer "+token), 200)
}

func TestInputValidation(t *testing.T) {
	h, _ := setup()
	for _, body := range []string{
		`null`, `{}`, `{"email":"not an email"}`, `{"email":"Dan <dan@example.com>"}`,
		`{"email":"dan@example.com","extra":true}`, `{"email":"dan@example.com"} {}`,
		`{"email":"` + strings.Repeat("a", 5000) + `"}`,
	} {
		status(t, request(h, "POST", "/auth/otp", body, ""), 400)
	}
	r := httptest.NewRequest("POST", "/auth/otp", strings.NewReader(`{"email":"dan@example.com"}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	status(t, w, 415)
}

func TestGenericResponseAndIPRateLimit(t *testing.T) {
	h, _ := setup()
	allowed := request(h, "POST", "/auth/otp", `{"email":"dan@example.com"}`, "")
	denied := request(h, "POST", "/auth/otp", `{"email":"other@example.com"}`, "")
	status(t, allowed, 202)
	status(t, denied, 202)
	if allowed.Body.String() != denied.Body.String() {
		t.Fatal("allowlist disclosed in response")
	}
	for range 28 {
		status(t, request(h, "POST", "/auth/otp", `{"email":"other@example.com"}`, ""), 202)
	}
	w := request(h, "POST", "/auth/otp", `{"email":"other@example.com"}`, "")
	status(t, w, 429)
	if w.Header().Get("Retry-After") == "" {
		t.Fatal("missing retry header")
	}
}

func TestSessionRejectsBadCodeAndReplay(t *testing.T) {
	h, s := setup()
	signIn(t, h, s)
	body, _ := json.Marshal(map[string]string{"email": "dan@example.com", "otp": s.code})
	status(t, request(h, "POST", "/auth/session", string(body), ""), 401)
	status(t, request(h, "POST", "/auth/session", `{"email":"dan@example.com","otp":"abc123"}`, ""), 400)
}
