package domain

import "errors"

var (
	ErrInvalid  = errors.New("invalid domain input")
	ErrNotFound = errors.New("entity not found")
	ErrConflict = errors.New("entity conflict")
)
