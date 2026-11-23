package iface

import (
	"context"

	"shipshape/internal/core/model"
)

// UserStore answers whether an account may sign in. Emails are passed already
// normalized (trimmed, lowercase). FindUser returns (nil, nil) for an unknown
// email and an error only when the answer could not be determined; callers must
// treat an error as "not allowed" (fail closed), never as "allowed".
type UserStore interface {
	FindUser(context.Context, string) (*model.User, error)
}
