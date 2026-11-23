package middleware

import (
	"errors"
	"fmt"
)

// ErrorLogFields extracts only diagnostic metadata, never error messages or
// request payloads. Structural interfaces keep SDK types out of HTTP handling;
// errors.As finds metadata through application and SDK wrapper errors.
func ErrorLogFields(err error) []any {
	fields := []any{"error_type", fmt.Sprintf("%T", err)}
	add := func(name, value string) {
		if safeDiagnosticID(value) {
			fields = append(fields, name, value)
		}
	}
	var operation interface {
		Service() string
		Operation() string
	}
	if errors.As(err, &operation) {
		add("aws_service", operation.Service())
		add("aws_operation", operation.Operation())
	}
	var api interface{ ErrorCode() string }
	if errors.As(err, &api) {
		add("aws_error_code", api.ErrorCode())
	}
	var response interface{ ServiceRequestID() string }
	if errors.As(err, &response) {
		add("aws_request_id", response.ServiceRequestID())
	}
	return fields
}

// Bound untrusted response metadata and exclude whitespace/control characters.
// This is not a license to pass arbitrary strings here: only SDK identifiers
// above are eligible, never Error(), ErrorMessage(), URLs or response bodies.
func safeDiagnosticID(value string) bool {
	if len(value) == 0 || len(value) > 256 {
		return false
	}
	for _, c := range value {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == ':' || c == '#' {
			continue
		}
		return false
	}
	return true
}
