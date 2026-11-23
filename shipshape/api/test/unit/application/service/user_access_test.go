package service_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"shipshape/internal/application/service"
	"shipshape/internal/core/model"
	"shipshape/internal/infrastructure/memory"
)

const userEmail = "friend@example.com"

// fakeUsers is a mutable user store so tests can add, remove, and break it
// between calls, the way console edits and outages happen in real use.
type fakeUsers struct {
	mu      sync.Mutex
	allowed map[string]bool
	err     error
	lookups int
}

func (f *fakeUsers) FindUser(_ context.Context, email string) (*model.User, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lookups++
	if f.err != nil {
		return nil, f.err
	}
	if !f.allowed[email] {
		return nil, nil
	}
	return &model.User{Email: email}, nil
}
func (f *fakeUsers) set(email string, ok bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.allowed == nil {
		f.allowed = map[string]bool{}
	}
	f.allowed[email] = ok
}
func (f *fakeUsers) fail(err error)   { f.mu.Lock(); defer f.mu.Unlock(); f.err = err }
func (f *fakeUsers) lookupCount() int { f.mu.Lock(); defer f.mu.Unlock(); return f.lookups }

func userFixture() (*service.AuthService, *captureSender, *fakeUsers) {
	sender := &captureSender{}
	users := &fakeUsers{}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// testEmail is the permanent administrator; userEmail exists only as a record.
	auth := service.NewAuthService(memory.New(), users, sender, []string{testEmail}, [32]byte{1}, func() time.Time { return now })
	return auth, sender, users
}

func signInAs(t *testing.T, auth *service.AuthService, sender *captureSender, email string) string {
	t.Helper()
	ctx := context.Background()
	if err := auth.RequestOTP(ctx, email); err != nil {
		t.Fatal(err)
	}
	token, _, err := auth.CreateSession(ctx, email, sender.last())
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestAccountWithoutARecordIsNeverEmailed(t *testing.T) {
	auth, sender, users := userFixture()
	if err := auth.RequestOTP(context.Background(), "stranger@example.com"); err != nil {
		t.Fatal(err)
	}
	if sender.count() != 0 {
		t.Fatal("an unknown account was sent a verification code")
	}
	if users.lookupCount() == 0 {
		t.Fatal("the user store was never consulted")
	}
	_, _, err := auth.CreateSession(context.Background(), "stranger@example.com", "123456")
	unauthorized(t, err)
}

func TestUserRecordGrantsTheFullSignInFlow(t *testing.T) {
	auth, sender, users := userFixture()
	users.set(userEmail, true)
	// Mixed case and padding must normalize to the stored lowercase key.
	token := signInAs(t, auth, sender, "  Friend@Example.COM ")
	principal, err := auth.Authenticate(context.Background(), token)
	if err != nil || principal.Email != userEmail {
		t.Fatalf("principal=%v err=%v", principal, err)
	}
	if sender.count() != 1 {
		t.Fatalf("sent %d codes, want 1", sender.count())
	}
}

func TestRemovingAUserRevokesTheirSessionImmediately(t *testing.T) {
	auth, sender, users := userFixture()
	users.set(userEmail, true)
	token := signInAs(t, auth, sender, userEmail)

	users.set(userEmail, false)
	_, err := auth.Authenticate(context.Background(), token)
	unauthorized(t, err)

	// Re-adding the user must not resurrect the old session: it was destroyed,
	// not merely masked while the user was absent.
	users.set(userEmail, true)
	_, err = auth.Authenticate(context.Background(), token)
	unauthorized(t, err)
}

func TestUserRemovedBeforeSessionExchangeCannotSignIn(t *testing.T) {
	auth, sender, users := userFixture()
	users.set(userEmail, true)
	if err := auth.RequestOTP(context.Background(), userEmail); err != nil {
		t.Fatal(err)
	}
	code := sender.last()
	users.set(userEmail, false)
	_, _, err := auth.CreateSession(context.Background(), userEmail, code)
	unauthorized(t, err)
}

func TestUserStoreFailureFailsClosed(t *testing.T) {
	boom := errors.New("user store unavailable")
	auth, sender, users := userFixture()
	users.set(userEmail, true)
	token := signInAs(t, auth, sender, userEmail)
	sent := sender.count()

	users.fail(boom)
	if err := auth.RequestOTP(context.Background(), userEmail); !errors.Is(err, boom) || sender.count() != sent {
		t.Fatal("an unreadable user store must not send codes")
	}
	if tok, _, err := auth.CreateSession(context.Background(), userEmail, "123456"); !errors.Is(err, boom) || tok != "" {
		t.Fatal("an unreadable user store must not issue sessions")
	}
	if principal, err := auth.Authenticate(context.Background(), token); !errors.Is(err, boom) || principal != nil {
		t.Fatal("an unreadable user store must not authenticate")
	}

	// An outage must not destroy valid sessions: once readable again, the
	// same token works.
	users.fail(nil)
	if _, err := auth.Authenticate(context.Background(), token); err != nil {
		t.Fatal("a transient outage destroyed a valid session")
	}
}

// The safeguard: administrators from configuration never depend on the user
// store, so a bad edit or outage cannot lock them out.
func TestAdministratorsKeepAccessWhenTheUserStoreFails(t *testing.T) {
	auth, sender, users := userFixture()
	users.fail(errors.New("user store unavailable"))
	token := signInAs(t, auth, sender, testEmail)
	principal, err := auth.Authenticate(context.Background(), token)
	if err != nil || principal.Email != testEmail {
		t.Fatal("administrator lost access during a user-store failure")
	}
	if users.lookupCount() != 0 {
		t.Fatal("administrators must never be looked up in the user store")
	}
	if !strings.Contains(sender.deliveries[0].email, testEmail) {
		t.Fatal("administrator code went to the wrong address")
	}
}
