// Package usecase implements application use cases on top of domain entities.
package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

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

// CreateBookmarkInput holds parameters for creating a bookmark.
type CreateBookmarkInput struct {
	URL   string
	Title string
}

// BookmarkOutput is the boundary DTO returned to outer layers.
type BookmarkOutput struct {
	ID        string
	URL       string
	Title     string
	CreatedAt time.Time
}

// BookmarkUsecase orchestrates bookmark operations.
type BookmarkUsecase struct {
	repo  domain.BookmarkRepository
	newID func() string
	now   func() time.Time
}

// NewBookmarkUsecase constructs a BookmarkUsecase with its dependencies.
func NewBookmarkUsecase(
	repo domain.BookmarkRepository,
	newID func() string,
	now func() time.Time,
) *BookmarkUsecase {
	return &BookmarkUsecase{
		repo:  repo,
		newID: newID,
		now:   now,
	}
}

// Create validates and stores a new bookmark.
func (u *BookmarkUsecase) Create(ctx context.Context, input CreateBookmarkInput) (BookmarkOutput, error) {
	bookmark, err := domain.NewBookmark(u.newID(), input.URL, input.Title, u.now())
	if err != nil {
		return BookmarkOutput{}, mapDomainError("create bookmark", err)
	}

	if err := u.repo.Save(ctx, bookmark); err != nil {
		return BookmarkOutput{}, mapDomainError("save bookmark", err)
	}

	return toBookmarkOutput(bookmark), nil
}

// Get retrieves a bookmark by ID.
func (u *BookmarkUsecase) Get(ctx context.Context, id string) (BookmarkOutput, error) {
	bookmark, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return BookmarkOutput{}, mapDomainError(fmt.Sprintf("get bookmark %q", id), err)
	}

	return toBookmarkOutput(bookmark), nil
}

// List returns all saved bookmarks.
func (u *BookmarkUsecase) List(ctx context.Context) ([]BookmarkOutput, error) {
	bookmarks, err := u.repo.List(ctx)
	if err != nil {
		return nil, mapDomainError("list bookmarks", err)
	}

	outputs := make([]BookmarkOutput, 0, len(bookmarks))
	for _, bookmark := range bookmarks {
		outputs = append(outputs, toBookmarkOutput(bookmark))
	}

	return outputs, nil
}

func toBookmarkOutput(bookmark domain.Bookmark) BookmarkOutput {
	return BookmarkOutput{
		ID:        bookmark.ID,
		URL:       bookmark.URL,
		Title:     bookmark.Title,
		CreatedAt: bookmark.CreatedAt,
	}
}

func mapDomainError(op string, err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidBookmarkID),
		errors.Is(err, domain.ErrInvalidURL),
		errors.Is(err, domain.ErrInvalidTitle):
		return fmt.Errorf("%s: %w: %w", op, ErrInvalidInput, err)
	case errors.Is(err, domain.ErrBookmarkNotFound):
		return fmt.Errorf("%s: %w: %w", op, ErrNotFound, err)
	case errors.Is(err, domain.ErrDuplicateBookmark):
		return fmt.Errorf("%s: %w: %w", op, ErrConflict, err)
	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}
