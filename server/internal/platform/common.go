// Package platform defines shared identifiers and boundary errors.
package platform

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
)

// ID returns an opaque identifier that needs no coordination across workers.
func ID() string { var b [16]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }

// Boundary errors map to stable response codes in the HTTP adapter.
var (
	ErrInvalid   = errors.New("invalid input")
	ErrAuth      = errors.New("authentication required")
	ErrForbidden = errors.New("permission denied")
	ErrConflict  = errors.New("record changed or already exists")
	ErrLimited   = errors.New("too many attempts")
)
