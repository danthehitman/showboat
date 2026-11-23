package iface

import (
	"context"
	"time"
)

type EmailSender interface {
	SendOTP(context.Context, string, string, time.Time) error
}
