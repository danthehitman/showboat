package service_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"testing"
	"time"

	"shipshape/internal/application/service"
	"shipshape/internal/core/iface"
	"shipshape/internal/core/model"
	"shipshape/internal/infrastructure/memory"
)

// Simulate a conditional-write conflict: the first proposed update did not
// commit; the callback is retried against a competitor's already-updated state.
type reapplyStore struct {
	iface.AuthStore
	first model.OTPState
	final model.OTPState
}

func (s *reapplyStore) UpdateOTP(_ context.Context, _ string, update func(*model.OTPState)) error {
	update(&s.first)
	update(&s.final)
	return nil
}

func TestConflictRetryCannotReuseSuccessfulVerification(t *testing.T) {
	now := time.Now()
	key := [32]byte{1}
	mac := hmac.New(sha256.New, key[:])
	mac.Write([]byte(testEmail + "\x00" + "123456"))
	var digest [32]byte
	copy(digest[:], mac.Sum(nil))
	store := &reapplyStore{AuthStore: memory.New(), first: model.OTPState{Digest: digest, ExpiresAt: now.Add(time.Minute)}}
	sender := &captureSender{}
	auth := service.NewAuthService(store, memory.NewUserStore(), sender, []string{testEmail}, key, func() time.Time { return now })
	_, _, err := auth.CreateSession(context.Background(), testEmail, "123456")
	unauthorized(t, err)
}

func TestConflictRetryCannotBypassRequestLimit(t *testing.T) {
	now := time.Now()
	store := &reapplyStore{AuthStore: memory.New(), final: model.OTPState{Requests: []time.Time{now, now, now}}}
	sender := &captureSender{}
	auth := service.NewAuthService(store, memory.NewUserStore(), sender, []string{testEmail}, [32]byte{1}, func() time.Time { return now })
	if err := auth.RequestOTP(context.Background(), testEmail); err != nil {
		t.Fatal(err)
	}
	if sender.count() != 0 {
		t.Fatal("uncommitted issuance sent a verification email")
	}
}
