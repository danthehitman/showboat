//go:build functional

package functional_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestBrowserAuthenticationLifecycle(t *testing.T) {
	a := newClient(t)
	headers := map[string]string{
		"Origin": "https://localhost:18443", "X-Showboat-Request": "1", "Content-Type": "application/json",
	}
	email := "browser@example.com"
	seen := map[string]bool{}
	for _, message := range messages(t, email) {
		seen[message.ID] = true
	}
	a.call(t, "POST", "/api/browser/otp", `{"email":"browser@example.com"}`, nil, 403)
	a.call(t, "POST", "/api/browser/otp", `{"email":"browser@example.com"}`, headers, 202)
	var code string
	deadline := time.Now().Add(5 * time.Second)
	for code == "" && time.Now().Before(deadline) {
		for _, message := range messages(t, email) {
			if !seen[message.ID] {
				matches := regexp.MustCompile(`verification code is ([0-9]{6})`).FindStringSubmatch(message.Body.Text)
				if len(matches) == 2 {
					code = matches[1]
				}
			}
		}
		if code == "" {
			time.Sleep(50 * time.Millisecond)
		}
	}
	if code == "" {
		t.Fatal("no browser OTP delivered to emulator")
	}
	body, responseHeaders := a.call(t, "POST", "/api/browser/session", sessionBody(email, code), headers, 201)
	response := &http.Response{Header: responseHeaders}
	cookies := response.Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].Domain != "" || cookies[0].Path != "/" || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatal("invalid browser cookie")
	}
	cookie := cookies[0]
	if strings.Contains(string(body), cookie.Value) || strings.Contains(string(body), "token") {
		t.Fatal("browser credential exposed in JSON")
	}
	// HTTP here is emulator transport; cookies are supplied explicitly. Real
	// browser Secure-cookie persistence is checked separately through local TLS.
	cookieHeaders := map[string]string{"Cookie": cookie.Name + "=" + cookie.Value}
	a.call(t, "GET", "/api/browser/me", "", cookieHeaders, 200)
	a.call(t, "GET", "/api/me", "", cookieHeaders, 401)
	a.call(t, "GET", "/api/browser/me", "", bearer(cookie.Value), 403)
	a.call(t, "DELETE", "/api/browser/session", "", cookieHeaders, 403)
	a.call(t, "GET", "/api/browser/me", "", cookieHeaders, 200)
	for key, value := range headers {
		cookieHeaders[key] = value
	}
	_, responseHeaders = a.call(t, "DELETE", "/api/browser/session", "", cookieHeaders, 204)
	response = &http.Response{Header: responseHeaders}
	if response.Cookies()[0].MaxAge != -1 {
		t.Fatal("logout did not expire browser cookie")
	}
	a.call(t, "GET", "/api/browser/me", "", cookieHeaders, 401)
}
