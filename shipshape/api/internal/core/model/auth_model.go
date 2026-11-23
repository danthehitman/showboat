package model

import "time"

// OTPState contains only a keyed digest, never a recoverable code.
type OTPState struct {
	Digest    [32]byte
	ExpiresAt time.Time
	Attempts  int
	Requests  []time.Time
}

type Session struct {
	Email     string
	Digest    [32]byte
	ExpiresAt time.Time
}
