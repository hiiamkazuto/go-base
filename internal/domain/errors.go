// Package domain defines core business entities, errors, and repository interfaces.
package domain

import "errors"

var (
	// ErrInvalid indicates a domain validation error.
	ErrInvalid = errors.New("invalid domain input")
	// ErrNotFound indicates that a domain entity does not exist.
	ErrNotFound = errors.New("entity not found")
	// ErrConflict indicates a uniqueness or state conflict for a domain entity.
	ErrConflict = errors.New("entity conflict")
)
