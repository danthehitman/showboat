package service_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"sync"
	"testing"
	"time"

	"shipshape/internal/application/service"
	coreerror "shipshape/internal/core/error"
	"shipshape/internal/core/model"
	"shipshape/internal/infrastructure/memory"
)

const testEmail = "dan@example.com"

type delivery struct{ email, code string }
type captureSender struct {
	mu         sync.Mutex
	deliveries []delivery
}

func (s *captureSender) SendOTP(_ context.Context, email, code string, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deliveries = append(s.deliveries, delivery{email, code})
	return nil
}
func (s *captureSender) last() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.deliveries[len(s.deliveries)-1].code
}
func (s *captureSender) count() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.deliveries) }

func fixture() (*service.AuthService, *captureSender, *time.Time) {
	sender := &captureSender{}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	auth := service.NewAuthService(memory.New(), memory.NewUserStore(), sender, []string{testEmail}, [32]byte{1}, func() time.Time { return now })
	return auth, sender, &now
}

func issue(t *testing.T, a *service.AuthService, s *captureSender) string {
	t.Helper()
	if err := a.RequestOTP(context.Background(), testEmail); err != nil {
		t.Fatal(err)
	}
	return s.last()
}
func login(t *testing.T, a *service.AuthService, code string) string {
	t.Helper()
	token, _, err := a.CreateSession(context.Background(), testEmail, code)
	if err != nil {
		t.Fatal(err)
	}
	return token
}
func unauthorized(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, coreerror.ErrUnauthorized) {
		t.Fatalf("want unauthorized, got %v", err)
	}
}

func TestSessionLifecycle(t *testing.T) {
	a, s, now := fixture()
	ctx := context.Background()
	code := issue(t, a, s)
	token := login(t, a, code)
	principal, err := a.Authenticate(ctx, token)
	if err != nil || principal.Email != testEmail {
		t.Fatalf("principal=%v err=%v", principal, err)
	}
	_, _, err = a.CreateSession(ctx, testEmail, code)
	unauthorized(t, err)
	*now = now.Add(service.SessionLifetime)
	_, err = a.Authenticate(ctx, token)
	unauthorized(t, err)
	token = login(t, a, issue(t, a, s))
	if err := a.Logout(ctx, token); err != nil {
		t.Fatal(err)
	}
	_, err = a.Authenticate(ctx, token)
	unauthorized(t, err)
}

func TestOTPExpiryAndAttempts(t *testing.T) {
	t.Run("expiry", func(t *testing.T) {
		a, s, now := fixture()
		code := issue(t, a, s)
		*now = now.Add(service.OTPLifetime)
		_, _, err := a.CreateSession(context.Background(), testEmail, code)
		unauthorized(t, err)
	})
	t.Run("five failed attempts invalidate", func(t *testing.T) {
		a, s, _ := fixture()
		code := issue(t, a, s)
		wrong := "000000"
		if wrong == code {
			wrong = "111111"
		}
		for range 5 {
			_, _, err := a.CreateSession(context.Background(), testEmail, wrong)
			unauthorized(t, err)
		}
		_, _, err := a.CreateSession(context.Background(), testEmail, code)
		unauthorized(t, err)
	})
}

func TestRequestLimitsAndAllowlist(t *testing.T) {
	a, s, now := fixture()
	ctx := context.Background()
	if err := a.RequestOTP(ctx, "stranger@example.com"); err != nil {
		t.Fatal(err)
	}
	if s.count() != 0 {
		t.Fatal("sent email outside allowlist")
	}
	for range 4 {
		issue(t, a, s)
	}
	if s.count() != 3 {
		t.Fatalf("got %d sends", s.count())
	}
	// The fourth request must not invalidate the third code.
	login(t, a, s.last())
	*now = now.Add(5 * time.Minute)
	issue(t, a, s)
	if s.count() != 4 {
		t.Fatal("request window did not reset")
	}
}

func TestSessionReplacementAndNormalization(t *testing.T) {
	a, s, _ := fixture()
	ctx := context.Background()
	if err := a.RequestOTP(ctx, " DAN@EXAMPLE.COM "); err != nil {
		t.Fatal(err)
	}
	old := login(t, a, s.last())
	next := login(t, a, issue(t, a, s))
	_, err := a.Authenticate(ctx, old)
	unauthorized(t, err)
	if _, err := a.Authenticate(ctx, next); err != nil {
		t.Fatal(err)
	}
	// Logging out an old token must not revoke its replacement.
	if err := a.Logout(ctx, old); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Authenticate(ctx, next); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentConsumption(t *testing.T) {
	a, s, _ := fixture()
	code := issue(t, a, s)
	var wg sync.WaitGroup
	results := make(chan error, 20)
	for range 20 {
		wg.Go(func() { _, _, err := a.CreateSession(context.Background(), testEmail, code); results <- err })
	}
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		} else {
			unauthorized(t, err)
		}
	}
	if successes != 1 {
		t.Fatalf("issued %d sessions from one OTP", successes)
	}
}

func TestConcurrentRequestLimit(t *testing.T) {
	a, s, _ := fixture()
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if err := a.RequestOTP(context.Background(), testEmail); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if s.count() != 3 {
		t.Fatalf("sent %d emails", s.count())
	}
}

func TestStoredCredentialsAreDigests(t *testing.T) {
	store := memory.New()
	sender := &captureSender{}
	key := [32]byte{1}
	a := service.NewAuthService(store, memory.NewUserStore(), sender, []string{testEmail}, key, time.Now)
	code := issue(t, a, sender)
	mac := hmac.New(sha256.New, key[:])
	mac.Write([]byte(testEmail + "\x00" + code))
	var expected [32]byte
	copy(expected[:], mac.Sum(nil))
	if err := store.UpdateOTP(context.Background(), testEmail, func(state *model.OTPState) {
		if state.Digest != expected {
			t.Fatal("OTP digest mismatch")
		}
	}); err != nil {
		t.Fatal(err)
	}
	token := login(t, a, code)
	if len(token) != 43 {
		t.Fatalf("unexpected token length %d", len(token))
	}
}
