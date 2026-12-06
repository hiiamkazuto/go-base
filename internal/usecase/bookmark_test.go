package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hiiamkazuto/go-base/internal/domain"
	"github.com/hiiamkazuto/go-base/internal/usecase"
)

type stubBookmarkRepo struct {
	items   map[string]domain.Bookmark
	saveErr error
	listErr error
}

func newStubBookmarkRepo() *stubBookmarkRepo {
	return &stubBookmarkRepo{items: make(map[string]domain.Bookmark)}
}

func (r *stubBookmarkRepo) Save(_ context.Context, bookmark domain.Bookmark) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	if _, exists := r.items[bookmark.ID]; exists {
		return domain.ErrDuplicateBookmark
	}
	r.items[bookmark.ID] = bookmark
	return nil
}

func (r *stubBookmarkRepo) FindByID(_ context.Context, id string) (domain.Bookmark, error) {
	bm, ok := r.items[id]
	if !ok {
		return domain.Bookmark{}, domain.ErrBookmarkNotFound
	}
	return bm, nil
}

func (r *stubBookmarkRepo) List(_ context.Context) ([]domain.Bookmark, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	result := make([]domain.Bookmark, 0, len(r.items))
	for _, bm := range r.items {
		result = append(result, bm)
	}
	return result, nil
}

func TestBookmarkUsecase_CreateAndGet(t *testing.T) {
	t.Parallel()

	fixedNow := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	repo := newStubBookmarkRepo()
	uc := usecase.NewBookmarkUsecase(
		repo,
		func() string { return "bm-001" },
		func() time.Time { return fixedNow },
	)

	ctx := t.Context()
	created, err := uc.Create(ctx, usecase.CreateBookmarkInput{
		URL:   "https://go.dev",
		Title: "The Go Programming Language",
	})
	if err != nil {
		t.Fatalf("Create() unexpected error = %v", err)
	}

	got, err := uc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get() unexpected error = %v", err)
	}
	if got != created {
		t.Errorf("Get() = %+v, want %+v", got, created)
	}

	list, err := uc.List(ctx)
	if err != nil {
		t.Fatalf("List() unexpected error = %v", err)
	}
	if len(list) != 1 || list[0] != created {
		t.Fatalf("List() = %+v, want [%+v]", list, created)
	}
}

func TestBookmarkUsecase_Errors(t *testing.T) {
	t.Parallel()

	repoErr := errors.New("storage unavailable")
	fixedNow := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)

	t.Run("invalid url", func(t *testing.T) {
		t.Parallel()

		uc := usecase.NewBookmarkUsecase(
			newStubBookmarkRepo(),
			func() string { return "bm-001" },
			func() time.Time { return fixedNow },
		)

		_, err := uc.Create(t.Context(), usecase.CreateBookmarkInput{
			URL:   "not-a-url",
			Title: "Invalid",
		})
		if !errors.Is(err, usecase.ErrInvalidInput) {
			t.Fatalf("Create() error = %v, want %v", err, usecase.ErrInvalidInput)
		}
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		uc := usecase.NewBookmarkUsecase(
			newStubBookmarkRepo(),
			func() string { return "bm-001" },
			func() time.Time { return fixedNow },
		)

		_, err := uc.Get(t.Context(), "missing")
		if !errors.Is(err, usecase.ErrNotFound) {
			t.Fatalf("Get() error = %v, want %v", err, usecase.ErrNotFound)
		}
	})

	t.Run("duplicate conflict", func(t *testing.T) {
		t.Parallel()

		uc := usecase.NewBookmarkUsecase(
			newStubBookmarkRepo(),
			func() string { return "bm-001" },
			func() time.Time { return fixedNow },
		)

		if _, err := uc.Create(t.Context(), usecase.CreateBookmarkInput{
			URL:   "https://go.dev",
			Title: "Go",
		}); err != nil {
			t.Fatalf("first Create() unexpected error = %v", err)
		}

		_, err := uc.Create(t.Context(), usecase.CreateBookmarkInput{
			URL:   "https://go.dev",
			Title: "Go",
		})
		if !errors.Is(err, usecase.ErrConflict) {
			t.Fatalf("second Create() error = %v, want %v", err, usecase.ErrConflict)
		}
	})

	t.Run("repository save failure", func(t *testing.T) {
		t.Parallel()

		repo := newStubBookmarkRepo()
		repo.saveErr = repoErr
		uc := usecase.NewBookmarkUsecase(
			repo,
			func() string { return "bm-001" },
			func() time.Time { return fixedNow },
		)

		_, err := uc.Create(t.Context(), usecase.CreateBookmarkInput{
			URL:   "https://go.dev",
			Title: "Go",
		})
		if !errors.Is(err, repoErr) {
			t.Fatalf("Create() error = %v, want %v", err, repoErr)
		}
	})

	t.Run("repository list failure", func(t *testing.T) {
		t.Parallel()

		repo := newStubBookmarkRepo()
		repo.listErr = repoErr
		uc := usecase.NewBookmarkUsecase(
			repo,
			func() string { return "bm-001" },
			func() time.Time { return fixedNow },
		)

		_, err := uc.List(t.Context())
		if !errors.Is(err, repoErr) {
			t.Fatalf("List() error = %v, want %v", err, repoErr)
		}
	})
}
