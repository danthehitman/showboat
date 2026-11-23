package email_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"shipshape/internal/infrastructure/email"
)

type senderFunc func(context.Context, string, string, time.Time) error

func (s senderFunc) SendOTP(ctx context.Context, recipient, code string, expires time.Time) error {
	return s(ctx, recipient, code, expires)
}

func TestDevLoggingAfterSuccessfulDelivery(t *testing.T) {
	var buffer bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buffer, nil))
	expires := time.Now().UTC().Add(time.Minute)
	calls := 0
	sender := email.DevLoggingSender{Logger: logger, Sender: senderFunc(func(ctx context.Context, recipient, code string, expiration time.Time) error {
		calls++
		if recipient != "fixture@example.com" || code != "123456" || !expiration.Equal(expires) {
			t.Error("delivery arguments changed")
		}
		if buffer.Len() != 0 {
			t.Error("code was logged before delivery succeeded")
		}
		return nil
	})}
	if err := sender.SendOTP(context.Background(), "fixture@example.com", "123456", expires); err != nil {
		t.Fatal(err)
	}
	var record map[string]any
	if err := json.Unmarshal(buffer.Bytes(), &record); err != nil {
		t.Fatal("missing development log")
	}
	if calls != 1 || record["msg"] != "DEVELOPMENT ONLY: email OTP" || record["level"] != "WARN" || record["otp"] != "123456" || record["recipient"] != "fixture@example.com" {
		t.Fatal("incorrect development OTP log")
	}
}

func TestDevLoggingDoesNotHideFailuresOrLogUndeliveredCodes(t *testing.T) {
	var buffer bytes.Buffer
	failure := errors.New("delivery failed")
	sender := email.DevLoggingSender{
		Logger: slog.New(slog.NewJSONHandler(&buffer, nil)),
		Sender: senderFunc(func(context.Context, string, string, time.Time) error { return failure }),
	}
	err := sender.SendOTP(context.Background(), "fixture@example.com", "123456", time.Now())
	if !errors.Is(err, failure) || buffer.Len() != 0 {
		t.Fatal("undelivered code was logged or failure hidden")
	}
}
