package domain

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
)

var (
	ErrInvalidBookmarkID    = fmt.Errorf("%w: bookmark id must not be empty", ErrInvalid)
	ErrInvalidBookmarkURL   = fmt.Errorf("%w: bookmark url must be a valid http or https URL", ErrInvalid)
	ErrInvalidBookmarkTitle = fmt.Errorf("%w: bookmark title must not be empty", ErrInvalid)
	ErrBookmarkNotFound     = fmt.Errorf("%w: bookmark not found", ErrNotFound)
	ErrDuplicateBookmark    = fmt.Errorf("%w: bookmark already exists", ErrConflict)
)

type Bookmark struct {
	ID        string
	URL       string
	Title     string
	CreatedAt time.Time
}

func NewBookmark(id, rawURL, title string, now time.Time) (Bookmark, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return Bookmark{}, ErrInvalidBookmarkID
	}

	rawURL = strings.TrimSpace(rawURL)
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return Bookmark{}, ErrInvalidBookmarkURL
	}

	title = strings.TrimSpace(title)
	if title == "" {
		return Bookmark{}, ErrInvalidBookmarkTitle
	}

	return Bookmark{
		ID:        id,
		URL:       parsed.String(),
		Title:     title,
		CreatedAt: now.UTC(),
	}, nil
}

type BookmarkRepository interface {
	Save(ctx context.Context, bookmark Bookmark) error
	FindByID(ctx context.Context, id string) (Bookmark, error)
	List(ctx context.Context) ([]Bookmark, error)
}
