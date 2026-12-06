package domain

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
)

var (
	// ErrInvalidBookmarkID is returned when a bookmark ID is empty.
	ErrInvalidBookmarkID = fmt.Errorf("%w: bookmark id must not be empty", ErrInvalid)
	// ErrInvalidBookmarkURL is returned when a bookmark URL is missing or not HTTP(S).
	ErrInvalidBookmarkURL = fmt.Errorf("%w: bookmark url must be a valid http or https URL", ErrInvalid)
	// ErrInvalidBookmarkTitle is returned when a bookmark title is empty.
	ErrInvalidBookmarkTitle = fmt.Errorf("%w: bookmark title must not be empty", ErrInvalid)
	// ErrBookmarkNotFound is returned when a bookmark cannot be found.
	ErrBookmarkNotFound = fmt.Errorf("%w: bookmark not found", ErrNotFound)
	// ErrDuplicateBookmark is returned when a bookmark with the same ID already exists.
	ErrDuplicateBookmark = fmt.Errorf("%w: bookmark already exists", ErrConflict)
)

// Bookmark represents a saved web link.
type Bookmark struct {
	ID        string
	URL       string
	Title     string
	CreatedAt time.Time
}

// NewBookmark validates inputs and constructs a Bookmark entity.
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

// BookmarkRepository defines persistence operations for bookmarks.
type BookmarkRepository interface {
	Save(ctx context.Context, bookmark Bookmark) error
	FindByID(ctx context.Context, id string) (Bookmark, error)
	List(ctx context.Context) ([]Bookmark, error)
}
