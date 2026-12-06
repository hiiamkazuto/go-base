// Package domain defines core business entities, errors, and repository interfaces.
package domain

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"
)

var (
	// ErrInvalidBookmarkID is returned when a bookmark ID is empty.
	ErrInvalidBookmarkID = errors.New("bookmark id must not be empty")
	// ErrInvalidURL is returned when a bookmark URL is missing or not HTTP(S).
	ErrInvalidURL = errors.New("bookmark url must be a valid http or https URL")
	// ErrInvalidTitle is returned when a bookmark title is empty.
	ErrInvalidTitle = errors.New("bookmark title must not be empty")
	// ErrBookmarkNotFound is returned when a bookmark cannot be found.
	ErrBookmarkNotFound = errors.New("bookmark not found")
	// ErrDuplicateBookmark is returned when a bookmark with the same ID already exists.
	ErrDuplicateBookmark = errors.New("bookmark already exists")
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
		return Bookmark{}, ErrInvalidURL
	}

	title = strings.TrimSpace(title)
	if title == "" {
		return Bookmark{}, ErrInvalidTitle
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
