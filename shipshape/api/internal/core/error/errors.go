// Package coreerror defines application errors independent of transport.
package coreerror

import "errors"

var ErrUnauthorized = errors.New("authentication required")
