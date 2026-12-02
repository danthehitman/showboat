// Package weberror owns HTTP errors and their public response mapping.
package weberror

import (
	"errors"
	"net/http"

	coreerror "shipshape/internal/core/error"
	"shipshape/internal/web/dto"
)

// Messages on these errors must be fixed, public-safe text, never raw SDK,
// decoder, storage, or credential-bearing error messages.
type BadRequestError struct{ Message string }

func (e BadRequestError) Error() string                 { return e.Message }
func (e BadRequestError) publicResponse() (int, string) { return http.StatusBadRequest, e.Message }

type UnsupportedMediaTypeError struct{ Message string }

func (e UnsupportedMediaTypeError) Error() string { return e.Message }
func (e UnsupportedMediaTypeError) publicResponse() (int, string) {
	return http.StatusUnsupportedMediaType, e.Message
}

type ForbiddenError struct{}

func (ForbiddenError) Error() string { return "request forbidden" }
func (ForbiddenError) publicResponse() (int, string) {
	return http.StatusForbidden, "request forbidden"
}

type TooManyRequestsError struct{}

func (TooManyRequestsError) Error() string { return "too many requests" }
func (TooManyRequestsError) publicResponse() (int, string) {
	return http.StatusTooManyRequests, "too many requests"
}

type publicError interface{ publicResponse() (int, string) }

// Response maps wrapped application/transport errors without exposing unknown
// error text. Unknown errors always get the same generic 500 response.
func Response(err error) (int, dto.ErrorResponse) {
	if errors.Is(err, coreerror.ErrUnauthorized) {
		return http.StatusUnauthorized, dto.ErrorResponse{Error: "authentication required"}
	}
	var public publicError
	if errors.As(err, &public) {
		status, message := public.publicResponse()
		return status, dto.ErrorResponse{Error: message}
	}
	return http.StatusInternalServerError, dto.ErrorResponse{Error: "internal server error"}
}
