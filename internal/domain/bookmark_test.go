package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/hiiamkazuto/go-base/internal/domain"
)

func TestNewBookmark(t *testing.T) {
	t.Parallel()

	fixedNow := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("JST", 9*60*60))

	tests := []struct {
		name      string
		id        string
		rawURL    string
		title     string
		wantURL   string
		wantTitle string
		wantErr   error
	}{
		{
			name:      "valid https bookmark",
			id:        "bm-1",
			rawURL:    " https://go.dev/doc/ ",
			title:     " Go Documentation ",
			wantURL:   "https://go.dev/doc/",
			wantTitle: "Go Documentation",
		},
		{
			name:      "valid http bookmark",
			id:        "bm-2",
			rawURL:    "http://example.com",
			title:     "Example",
			wantURL:   "http://example.com",
			wantTitle: "Example",
		},
		{
			name:    "empty id",
			id:      "   ",
			rawURL:  "https://go.dev",
			title:   "Go",
			wantErr: domain.ErrInvalidBookmarkID,
		},
		{
			name:    "empty url",
			id:      "bm-1",
			rawURL:  "",
			title:   "Go",
			wantErr: domain.ErrInvalidBookmarkURL,
		},
		{
			name:    "unsupported scheme",
			id:      "bm-1",
			rawURL:  "ftp://example.com/file",
			title:   "FTP",
			wantErr: domain.ErrInvalidBookmarkURL,
		},
		{
			name:    "missing host",
			id:      "bm-1",
			rawURL:  "https:///path-only",
			title:   "Missing Host",
			wantErr: domain.ErrInvalidBookmarkURL,
		},
		{
			name:    "empty title",
			id:      "bm-1",
			rawURL:  "https://go.dev",
			title:   "  ",
			wantErr: domain.ErrInvalidBookmarkTitle,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := domain.NewBookmark(tt.id, tt.rawURL, tt.title, fixedNow)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewBookmark() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}

			if got.ID != tt.id {
				t.Errorf("ID = %q, want %q", got.ID, tt.id)
			}
			if got.URL != tt.wantURL {
				t.Errorf("URL = %q, want %q", got.URL, tt.wantURL)
			}
			if got.Title != tt.wantTitle {
				t.Errorf("Title = %q, want %q", got.Title, tt.wantTitle)
			}
			if !got.CreatedAt.Equal(fixedNow.UTC()) || got.CreatedAt.Location() != time.UTC {
				t.Errorf("CreatedAt = %v, want %v (UTC)", got.CreatedAt, fixedNow.UTC())
			}
		})
	}
}
