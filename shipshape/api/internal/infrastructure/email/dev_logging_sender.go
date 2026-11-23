package email

import (
	"context"
	"log/slog"
	"time"

	"shipshape/internal/core/iface"
)

// DevLoggingSender decorates local email delivery only. Log after successful
// delivery, never on failure. The composition root must not use this in AWS.
type DevLoggingSender struct {
	Sender iface.EmailSender
	Logger *slog.Logger
}

func (s DevLoggingSender) SendOTP(ctx context.Context, recipient, code string, expires time.Time) error {
	if err := s.Sender.SendOTP(ctx, recipient, code, expires); err != nil {
		return err
	}
	return (DevSender{Logger: s.Logger}).SendOTP(ctx, recipient, code, expires)
}

var _ iface.EmailSender = DevLoggingSender{}
