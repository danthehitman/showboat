// Package apperror defines application errors independent of transport.
package apperror

import "errors"

var ErrUnauthorized = errors.New("authentication required")
