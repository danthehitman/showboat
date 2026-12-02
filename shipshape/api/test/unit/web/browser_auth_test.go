package web_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"shipshape/internal/application/service"
	"shipshape/internal/core/iface"
	"shipshape/internal/core/model"
	"shipshape/internal/infrastructure/memory"
	"shipshape/internal/web"
	"shipshape/internal/web/utils"
)

const browserOrigin = "https://arkcolabs.com"

func browserSetup() (http.Handler, *sender, *time.Time) {
	s := &sender{}
	now := time.Now()
	auth := service.NewAuthService(memory.New(), memory.NewUserStore(), s, []string{"dan@example.com"}, [32]byte{1}, func() time.Time { return now })
	return web.NewBrowserHandler(auth, 1000, slog.New(slog.NewTextHandler(io.Discard, nil)), browserOrigin), s, &now
}

func browserRequest(h http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", browserOrigin)
	r.Header.Set("X-Showboat-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func browserSignIn(t *testing.T, h http.Handler, s *sender) *http.Cookie {
	t.Helper()
	status(t, browserRequest(h, "POST", "/api/browser/otp", `{"email":"dan@example.com"}`, nil), 202)
	body, _ := json.Marshal(map[string]string{"email": "dan@example.com", "otp": s.code})
	w := browserRequest(h, "POST", "/api/browser/session", string(body), nil)
	status(t, w, 201)
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("missing session cookie")
	}
	cookie := cookies[0]
	if cookie.Name != utils.BrowserSessionCookie || !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.Domain != "" || !cookie.Expires.After(time.Now()) {
		t.Fatalf("invalid cookie attributes: %s", cookie.Name)
	}
	if strings.Contains(w.Body.String(), cookie.Value) || strings.Contains(w.Body.String(), "token") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("credential exposed or cache protection missing")
	}
	return cookie
}

func TestBrowserSessionLifecycleAndTransportIsolation(t *testing.T) {
	h, s, _ := browserSetup()
	cookie := browserSignIn(t, h, s)
	w := browserRequest(h, "GET", "/api/browser/me", "", cookie)
	status(t, w, 200)
	if w.Body.String() != "{\"email\":\"dan@example.com\"}\n" || w.Header().Get("Set-Cookie") != "" {
		t.Fatal("identity should not refresh cookie lifetime")
	}
	status(t, browserRequest(h, "GET", "/api/me", "", cookie), 401)
	status(t, browserRequest(h, "DELETE", "/auth/session", "", cookie), 401)
	status(t, request(h, "GET", "/api/browser/me", "", "Bearer "+cookie.Value), 403)
	// A real bearer sign-in still returns JSON, sets no cookies, and replaces
	// the browser session under the existing one-session-per-email policy.
	token := signIn(t, h, s)
	w = browserRequest(h, "GET", "/api/browser/me", "", cookie)
	status(t, w, 401)
	if w.Header().Get("WWW-Authenticate") != "" || w.Result().Cookies()[0].MaxAge != -1 {
		t.Fatal("browser expiry must clear cookie without advertising bearer auth")
	}
	status(t, request(h, "GET", "/api/me", "", "Bearer "+token), 200)
	cookie = browserSignIn(t, h, s)
	status(t, request(h, "GET", "/api/me", "", "Bearer "+token), 401)
	w = browserRequest(h, "DELETE", "/api/browser/session", "", cookie)
	status(t, w, 204)
	if w.Result().Cookies()[0].MaxAge != -1 {
		t.Fatal("logout did not clear cookie")
	}
	status(t, browserRequest(h, "GET", "/api/browser/me", "", cookie), 401)
}

func TestBrowserSessionExpiry(t *testing.T) {
	h, s, now := browserSetup()
	cookie := browserSignIn(t, h, s)
	*now = now.Add(service.SessionLifetime)
	w := browserRequest(h, "GET", "/api/browser/me", "", cookie)
	status(t, w, 401)
	if w.Result().Cookies()[0].MaxAge != -1 {
		t.Fatal("expired cookie was not cleared")
	}
}

func TestBrowserCSRFRejectsBeforeAuthenticationAndIssuance(t *testing.T) {
	for _, path := range []string{"/api/browser/otp", "/api/browser/session"} {
		for _, tc := range []struct{ name, origin, custom, site string }{
			{"missing origin", "", "1", ""},
			{"null origin", "null", "1", ""},
			{"wrong origin", "https://evil.example", "1", ""},
			{"sibling origin", "https://other.arkcolabs.com", "1", "same-site"},
			{"missing custom header", browserOrigin, "", ""},
			{"wrong custom header", browserOrigin, "yes", ""},
			{"cross-site metadata", browserOrigin, "1", "cross-site"},
		} {
			t.Run(path+tc.name, func(t *testing.T) {
				h, s, _ := browserSetup()
				r := httptest.NewRequest("POST", path, strings.NewReader(`{"email":"dan@example.com","otp":"123456"}`))
				r.Header.Set("Origin", tc.origin)
				r.Header.Set("X-Showboat-Request", tc.custom)
				r.Header.Set("Sec-Fetch-Site", tc.site)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				status(t, w, 403)
				if s.code != "" || w.Header().Get("Set-Cookie") != "" || w.Header().Get("Access-Control-Allow-Origin") != "" || w.Header().Get("Cache-Control") != "no-store" {
					t.Fatal("CSRF rejection had a side effect or granted CORS")
				}
			})
		}
	}
}

func TestBrowserLogoutCSRFAndDuplicateCookies(t *testing.T) {
	h, s, _ := browserSetup()
	cookie := browserSignIn(t, h, s)
	r := httptest.NewRequest("DELETE", "/api/browser/session", nil)
	r.AddCookie(cookie)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	status(t, w, 403)
	status(t, browserRequest(h, "GET", "/api/browser/me", "", cookie), 200)
	r = httptest.NewRequest("GET", "/api/browser/me", nil)
	r.AddCookie(cookie)
	r.AddCookie(cookie)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	status(t, w, 401)
	// Rejected ambiguous credentials must not delete the real session.
	status(t, browserRequest(h, "GET", "/api/browser/me", "", cookie), 200)
}

type browserDependencyFailure struct{ iface.AuthService }

func (browserDependencyFailure) Authenticate(context.Context, string) (*model.Principal, error) {
	return nil, errors.New("private dependency message")
}

func TestBrowserDependencyFailureDoesNotClearSession(t *testing.T) {
	h := web.NewBrowserHandler(browserDependencyFailure{}, 30, slog.New(slog.NewTextHandler(io.Discard, nil)), browserOrigin)
	w := browserRequest(h, "GET", "/api/browser/me", "", &http.Cookie{Name: utils.BrowserSessionCookie, Value: "private-token"})
	status(t, w, 500)
	if w.Header().Get("Set-Cookie") != "" || strings.Contains(w.Body.String(), "private") {
		t.Fatal("dependency failure cleared session or exposed diagnostics")
	}
}

func TestBrowserPreflightAndDuplicateSecurityHeadersAreRejected(t *testing.T) {
	h, _, _ := browserSetup()
	r := httptest.NewRequest("OPTIONS", "/api/browser/session", nil)
	r.Header.Set("Origin", "https://evil.example")
	r.Header.Set("Access-Control-Request-Method", "POST")
	r.Header.Set("Access-Control-Request-Headers", "x-showboat-request,content-type")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	status(t, w, 405)
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("cross-origin preflight was granted")
	}
	for _, header := range []string{"Origin", "X-Showboat-Request"} {
		r = httptest.NewRequest("POST", "/api/browser/otp", nil)
		r.Header.Set("Origin", browserOrigin)
		r.Header.Set("X-Showboat-Request", "1")
		r.Header.Add(header, r.Header.Get(header))
		w = httptest.NewRecorder()
		h.ServeHTTP(w, r)
		status(t, w, 403)
	}
}

func TestBrowserAPIIsDisabledByDefaultAndRateLimitedWhenEnabled(t *testing.T) {
	h, _ := setup()
	status(t, browserRequest(h, "GET", "/api/browser/me", "", nil), 404)
	s := &sender{}
	auth := service.NewAuthService(memory.New(), memory.NewUserStore(), s, []string{"dan@example.com"}, [32]byte{1}, time.Now)
	h = web.NewBrowserHandler(auth, 1, slog.New(slog.NewTextHandler(io.Discard, nil)), browserOrigin)
	status(t, browserRequest(h, "POST", "/api/browser/otp", `{"email":"dan@example.com"}`, nil), 202)
	status(t, browserRequest(h, "POST", "/api/browser/otp", `{"email":"dan@example.com"}`, nil), 429)
}
