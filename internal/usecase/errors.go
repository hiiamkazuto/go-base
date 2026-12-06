package usecase

import (
	"errors"
	"fmt"

	"github.com/hiiamkazuto/go-base/internal/domain"
)

var (
	// ErrInvalidInput is returned when usecase input violates domain validation.
	ErrInvalidInput = errors.New("invalid input")
	// ErrNotFound is returned when the requested resource does not exist.
	ErrNotFound = errors.New("not found")
	// ErrConflict is returned when a resource conflicts with an existing one.
	ErrConflict = errors.New("conflict")
)

func mapDomainError(op string, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalid):
		return fmt.Errorf("%s: %w: %w", op, ErrInvalidInput, err)
	case errors.Is(err, domain.ErrNotFound):
		return fmt.Errorf("%s: %w: %w", op, ErrNotFound, err)
	case errors.Is(err, domain.ErrConflict):
		return fmt.Errorf("%s: %w: %w", op, ErrConflict, err)
	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}
