package iface

import (
	"context"

	"shipshape/internal/core/model"
)

// AuthStore must apply each UpdateOTP transition atomically. The callback must
// not perform external side effects. It may be called again with fresh state on
// conflict; callers must reset any captured result on every invocation.
// Implementations must not retain aliases.
type AuthStore interface {
	UpdateOTP(context.Context, string, func(*model.OTPState)) error
	ReplaceSession(context.Context, model.Session) error
	FindSession(context.Context, [32]byte) (*model.Session, error)
	DeleteSession(context.Context, [32]byte) error
}
