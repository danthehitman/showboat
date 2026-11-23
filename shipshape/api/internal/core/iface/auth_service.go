package iface

import (
	"context"
	"time"

	"shipshape/internal/core/model"
)

type AuthService interface {
	RequestOTP(context.Context, string) error
	CreateSession(context.Context, string, string) (string, time.Time, error)
	Authenticate(context.Context, string) (*model.Principal, error)
	Logout(context.Context, string) error
}
