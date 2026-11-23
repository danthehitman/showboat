package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"
	"time"

	coreerror "shipshape/internal/core/error"
	"shipshape/internal/core/iface"
	"shipshape/internal/core/model"
)

const (
	OTPLifetime     = 5 * time.Minute
	SessionLifetime = 24 * time.Hour
)

type AuthService struct {
	store  iface.AuthStore
	users  iface.UserStore
	sender iface.EmailSender
	admins map[string]bool
	key    [32]byte
	now    func() time.Time
}

// NewAuthService receives its clock explicitly; production uses time.Now.
// emails are permanent administrators from configuration: they never need a
// user record, so they keep access even if the user store is unavailable or
// edited incorrectly. Every other account must exist in users.
func NewAuthService(store iface.AuthStore, users iface.UserStore, sender iface.EmailSender, emails []string, key [32]byte, now func() time.Time) *AuthService {
	admins := make(map[string]bool, len(emails))
	for _, email := range emails {
		admins[normalize(email)] = true
	}
	return &AuthService{store: store, users: users, sender: sender, admins: admins, key: key, now: now}
}

func normalize(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// allowed reports whether email may sign in: a permanent administrator, or an
// account with a user record. A lookup error is returned, never converted to
// "allowed", so callers fail closed. Administrators skip the lookup entirely.
func (a *AuthService) allowed(ctx context.Context, email string) (bool, error) {
	if a.admins[email] {
		return true, nil
	}
	user, err := a.users.FindUser(ctx, email)
	if err != nil {
		return false, err
	}
	return user != nil, nil
}

func (a *AuthService) otpDigest(email, code string) [32]byte {
	mac := hmac.New(sha256.New, a.key[:])
	mac.Write([]byte(email + "\x00" + code))
	var digest [32]byte
	copy(digest[:], mac.Sum(nil))
	return digest
}

// RequestOTP intentionally does not disclose whether the email is allowed or
// rate limited. HTTP maps successful calls to the same generic response.
func (a *AuthService) RequestOTP(ctx context.Context, email string) error {
	email = normalize(email)
	ok, err := a.allowed(ctx, email)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	value, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", value.Int64())
	now := a.now().UTC()
	expires := now.Add(OTPLifetime)
	issued := false
	err = a.store.UpdateOTP(ctx, email, func(state *model.OTPState) {
		issued = false // A storage conflict may reapply this transition.
		recent := make([]time.Time, 0, 3)
		for _, t := range state.Requests {
			if t.After(now.Add(-5 * time.Minute)) {
				recent = append(recent, t)
			}
		}
		state.Requests = recent
		if len(recent) >= 3 {
			return
		}
		state.Requests = append(recent, now)
		state.Digest = a.otpDigest(email, code)
		state.ExpiresAt = expires
		state.Attempts = 0
		issued = true
	})
	if err != nil || !issued {
		return err
	}
	return a.sender.SendOTP(ctx, email, code, expires)
}

func (a *AuthService) CreateSession(ctx context.Context, email, code string) (string, time.Time, error) {
	email = normalize(email)
	ok, err := a.allowed(ctx, email)
	if err != nil {
		return "", time.Time{}, err
	}
	if !ok {
		return "", time.Time{}, coreerror.ErrUnauthorized
	}
	now := a.now().UTC()
	valid := false
	digest := a.otpDigest(email, code)
	err = a.store.UpdateOTP(ctx, email, func(state *model.OTPState) {
		valid = false // Only the successfully committed transition may issue a session.
		if !now.Before(state.ExpiresAt) || state.Attempts >= 5 {
			return
		}
		state.Attempts++
		if subtle.ConstantTimeCompare(digest[:], state.Digest[:]) == 1 {
			valid = true
			state.ExpiresAt = time.Time{} // consume atomically, before issuing a session
			state.Digest = [32]byte{}
		} else if state.Attempts >= 5 {
			state.ExpiresAt = time.Time{}
			state.Digest = [32]byte{}
		}
	})
	if err != nil {
		return "", time.Time{}, err
	}
	if !valid {
		return "", time.Time{}, coreerror.ErrUnauthorized
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	expires := now.Add(SessionLifetime)
	err = a.store.ReplaceSession(ctx, model.Session{Email: email, Digest: sha256.Sum256([]byte(token)), ExpiresAt: expires})
	if err != nil {
		return "", time.Time{}, err
	}
	return token, expires, nil
}

func (a *AuthService) Authenticate(ctx context.Context, token string) (*model.Principal, error) {
	if token == "" {
		return nil, coreerror.ErrUnauthorized
	}
	digest := sha256.Sum256([]byte(token))
	session, err := a.store.FindSession(ctx, digest)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, coreerror.ErrUnauthorized
	}
	// A session is only as good as the account behind it: removing a user
	// revokes their session on the next request, not at expiry.
	ok := a.now().Before(session.ExpiresAt)
	if ok {
		var err error
		if ok, err = a.allowed(ctx, session.Email); err != nil {
			return nil, err
		}
	}
	if !ok {
		if err := a.store.DeleteSession(ctx, digest); err != nil {
			return nil, err
		}
		return nil, coreerror.ErrUnauthorized
	}
	return &model.Principal{Email: session.Email}, nil
}

func (a *AuthService) Logout(ctx context.Context, token string) error {
	return a.store.DeleteSession(ctx, sha256.Sum256([]byte(token)))
}

var _ iface.AuthService = (*AuthService)(nil)
