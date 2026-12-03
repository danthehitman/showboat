package email

import (
	"context"
	"log/slog"
	"time"

	"shipshape/internal/core/iface"
)

// DevSender exposes codes in logs. Never wire this into a deployed service.
type DevSender struct{ Logger *slog.Logger }

func (s DevSender) SendOTP(ctx context.Context, recipient, code string, expires time.Time) error {
	s.Logger.WarnContext(ctx, "DEVELOPMENT ONLY: email OTP", "recipient", recipient, "otp", code, "expires_at", expires)
	return nil
}

var _ iface.EmailSender = DevSender{}
