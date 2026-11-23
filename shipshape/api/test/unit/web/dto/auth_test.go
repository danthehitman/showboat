package dto_test

import (
	"testing"

	"shipshape/internal/web/dto"
)

func TestOTPRequestValidation(t *testing.T) {
	for _, tc := range []struct {
		email string
		valid bool
	}{
		{"dan@example.com", true},
		{" DAN@EXAMPLE.COM ", true},
		{"", false},
		{"not an email", false},
		{"Dan <dan@example.com>", false},
	} {
		t.Run(tc.email, func(t *testing.T) {
			err := (dto.OTPRequest{Email: tc.email}).Validate()
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, got %v", tc.valid, err)
			}
		})
	}
}

func TestSessionCreateRequestValidation(t *testing.T) {
	for _, tc := range []struct {
		name, email, code string
		valid             bool
	}{
		{"six digits", "dan@example.com", "012345", true},
		{"missing email", "", "012345", false},
		{"missing code", "dan@example.com", "", false},
		{"short code", "dan@example.com", "12345", false},
		{"long code", "dan@example.com", "1234567", false},
		{"letters", "dan@example.com", "abc123", false},
		{"non ASCII digits", "dan@example.com", "１２", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := (dto.SessionCreateRequest{Email: tc.email, OTP: tc.code}).Validate()
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, got %v", tc.valid, err)
			}
		})
	}
}
