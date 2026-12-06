// Package usecase implements application use cases on top of domain entities.
package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/hiiamkazuto/go-base/internal/domain"
)

// CreateBookmarkInput holds parameters for creating a bookmark.
type CreateBookmarkInput struct {
	URL   string
	Title string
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
func (u *BookmarkUsecase) Create(ctx context.Context, input CreateBookmarkInput) (domain.Bookmark, error) {
	bookmark, err := domain.NewBookmark(u.newID(), input.URL, input.Title, u.now())
	if err != nil {
		return domain.Bookmark{}, fmt.Errorf("create bookmark: %w", err)
	}

	if err := u.repo.Save(ctx, bookmark); err != nil {
		return domain.Bookmark{}, fmt.Errorf("save bookmark: %w", err)
	}

	return bookmark, nil
}

// Get retrieves a bookmark by ID.
func (u *BookmarkUsecase) Get(ctx context.Context, id string) (domain.Bookmark, error) {
	bookmark, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return domain.Bookmark{}, fmt.Errorf("get bookmark %q: %w", id, err)
	}

	return bookmark, nil
}

// List returns all saved bookmarks.
func (u *BookmarkUsecase) List(ctx context.Context) ([]domain.Bookmark, error) {
	bookmarks, err := u.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list bookmarks: %w", err)
	}

	return bookmarks, nil
}
