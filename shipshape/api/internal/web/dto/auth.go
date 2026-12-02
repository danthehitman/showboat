package dto

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

// Request and response DTOs define the HTTP contract, not core models.
type OTPRequest struct {
	Email string `json:"email"`
}

func (r OTPRequest) Validate() error {
	if !validEmail(r.Email) {
		return errors.New("invalid email")
	}
	return nil
}

type OTPResponse struct {
	Message string `json:"message"`
}

type SessionCreateRequest struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

func (r SessionCreateRequest) Validate() error {
	if !validEmail(r.Email) || !validOTP(r.OTP) {
		return errors.New("invalid email or OTP format")
	}
	return nil
}

// SessionResponse returns the credential once at sign-in. Clients must protect
// it and send it only in the Authorization header on subsequent requests.
type SessionResponse struct {
	Token     string    `json:"token"`
	TokenType string    `json:"token_type"`
	ExpiresAt time.Time `json:"expires_at"`
}

// BrowserSessionResponse never contains the session credential.
type BrowserSessionResponse struct {
	ExpiresAt time.Time `json:"expires_at"`
}

type IdentityResponse struct {
	Email string `json:"email"`
}

func validEmail(email string) bool {
	email = strings.TrimSpace(email)
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email && len(email) <= 254
}

func validOTP(code string) bool {
	if len(code) != 6 {
		return false
	}
	for _, c := range code {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
