package utils

import (
	"net/http"
	"time"
)

const BrowserSessionCookie = "__Host-showboat_session"

// BrowserToken rejects duplicate session cookies instead of choosing an
// ambiguous credential. Authorization headers are rejected by BrowserGuard.
func BrowserToken(r *http.Request) string {
	var token string
	count := 0
	for _, cookie := range r.Cookies() {
		if cookie.Name == BrowserSessionCookie {
			count++
			token = cookie.Value
		}
	}
	if count != 1 {
		return ""
	}
	return token
}

func SetBrowserSession(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name: BrowserSessionCookie, Value: token, Path: "/",
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Expires: expires.UTC(),
	})
}

func ClearBrowserSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: BrowserSessionCookie, Value: "", Path: "/",
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Expires: time.Unix(1, 0).UTC(), MaxAge: -1,
	})
}
