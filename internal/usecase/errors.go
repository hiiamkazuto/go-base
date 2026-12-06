package usecase

import "errors"

var (
	// ErrInvalidInput is returned when usecase input violates domain validation.
	ErrInvalidInput = errors.New("invalid input")
	// ErrNotFound is returned when the requested resource does not exist.
	ErrNotFound = errors.New("not found")
	// ErrConflict is returned when a resource conflicts with an existing one.
	ErrConflict = errors.New("conflict")
)
