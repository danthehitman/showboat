package middleware

import (
	"net/http"

	weberror "shipshape/internal/web/error"
)

// BrowserGuard isolates cookie transport and prevents CSRF, including login
// CSRF. An exact configured Origin plus a non-simple header is required on
// writes. Cross-origin scripts cannot add that header without a successful
// CORS preflight; this API grants no CORS access. SameSite is additional defense.
func BrowserGuard(origin string, next AppHandler) AppHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		if len(r.Header.Values("Authorization")) != 0 {
			return weberror.ForbiddenError{}
		}
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
			return weberror.ForbiddenError{}
		}
		origins := r.Header.Values("Origin")
		if len(origins) > 1 || (len(origins) == 1 && origins[0] != origin) {
			return weberror.ForbiddenError{}
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if len(origins) != 1 || len(r.Header.Values("X-Showboat-Request")) != 1 || r.Header.Get("X-Showboat-Request") != "1" {
				return weberror.ForbiddenError{}
			}
		}
		return next(w, r)
	}
}
