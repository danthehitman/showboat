package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	weberror "shipshape/internal/web/error"
	"shipshape/internal/web/utils"
)

// AppHandler returns errors before writing a successful response. The outer
// adapter maps them once; handlers never expose raw dependency errors themselves.
type AppHandler func(http.ResponseWriter, *http.Request) error

func ErrorHandler(logger *slog.Logger, next AppHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		markRoute(r.Context(), r.Pattern)
		wrapped, response := captureResponse(w)
		err := next(wrapped, r)
		if err == nil {
			if !response.committed && !response.hijacked {
				wrapped.WriteHeader(http.StatusOK)
			}
			return
		}
		requestLog := LoggerFromContext(r.Context(), logger)
		if response.committed || response.hijacked {
			// An HTTP response cannot be replaced after headers/body/hijack. Log the
			// programming/transport failure but never append a second JSON document.
			requestLog.ErrorContext(r.Context(), "HTTP handler failed after response started", ErrorLogFields(err)...)
			return
		}
		status, body := weberror.Response(err)
		if status >= 500 {
			requestLog.ErrorContext(r.Context(), "HTTP handler failed", ErrorLogFields(err)...)
		}
		switch status {
		case http.StatusUnauthorized:
			if !strings.HasPrefix(r.URL.Path, "/api/browser/") {
				wrapped.Header().Set("WWW-Authenticate", "Bearer")
			}
		case http.StatusTooManyRequests:
			wrapped.Header().Set("Retry-After", "60")
		}
		if err := utils.WriteJSON(wrapped, status, body); err != nil {
			requestLog.ErrorContext(r.Context(), "HTTP error response failed", ErrorLogFields(err)...)
		}
	})
}
