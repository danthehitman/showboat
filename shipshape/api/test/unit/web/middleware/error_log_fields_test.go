package middleware_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"shipshape/internal/web/middleware"
)

type diagnosticError struct{ value string }

func (e diagnosticError) Error() string            { panic("must not format raw errors") }
func (e diagnosticError) Service() string          { return e.value }
func (e diagnosticError) Operation() string        { return e.value }
func (e diagnosticError) ErrorCode() string        { return e.value }
func (e diagnosticError) ServiceRequestID() string { return e.value }

func TestErrorLogFieldsOmitUnsafeOrEmptyMetadata(t *testing.T) {
	for _, value := range []string{"", "email@example.com", "message with spaces", "https://secret", "line\nbreak", strings.Repeat("x", 257)} {
		fields := middleware.ErrorLogFields(diagnosticError{value: value})
		if len(fields) != 2 || fields[0] != "error_type" {
			t.Fatal("unsafe metadata was not omitted")
		}
	}
}

func TestErrorLogFieldsSupportPlainAndNilErrors(t *testing.T) {
	for _, err := range []error{nil, errors.New("raw-secret"), fmt.Errorf("wrapper: %w", errors.New("raw-secret"))} {
		fields := middleware.ErrorLogFields(err)
		if len(fields) != 2 || fields[0] != "error_type" {
			t.Fatal("plain error should have only its type logged")
		}
	}
}
