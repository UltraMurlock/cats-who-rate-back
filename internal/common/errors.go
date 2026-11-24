package common

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrValidationError    = errors.New("validation error")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrConflict           = errors.New("conflict")
)
