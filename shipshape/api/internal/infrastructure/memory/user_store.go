package memory

import (
	"context"
	"strings"

	"shipshape/internal/core/iface"
	"shipshape/internal/core/model"
)

// UserStore is a development-only, immutable set of users fixed at
// construction, so it is safe for concurrent use without locking.
type UserStore struct{ users map[string]bool }

func NewUserStore(emails ...string) *UserStore {
	users := make(map[string]bool, len(emails))
	for _, email := range emails {
		users[strings.ToLower(strings.TrimSpace(email))] = true
	}
	return &UserStore{users: users}
}

func (s *UserStore) FindUser(ctx context.Context, email string) (*model.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !s.users[email] {
		return nil, nil
	}
	return &model.User{Email: email}, nil
}

var _ iface.UserStore = (*UserStore)(nil)
