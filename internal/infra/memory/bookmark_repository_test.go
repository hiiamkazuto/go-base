package memory_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/hiiamkazuto/go-base/internal/domain"
	"github.com/hiiamkazuto/go-base/internal/infra/memory"
)

func TestBookmarkRepository_CRUD(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	repo := memory.NewBookmarkRepository()

	t1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Minute)

	bm2, err := domain.NewBookmark("bm-2", "https://example.org", "Second", t2)
	if err != nil {
		t.Fatalf("NewBookmark(bm-2) error = %v", err)
	}
	bm1, err := domain.NewBookmark("bm-1", "https://example.com", "First", t1)
	if err != nil {
		t.Fatalf("NewBookmark(bm-1) error = %v", err)
	}

	if err = repo.Save(ctx, bm2); err != nil {
		t.Fatalf("Save(bm2) error = %v", err)
	}
	if err = repo.Save(ctx, bm1); err != nil {
		t.Fatalf("Save(bm1) error = %v", err)
	}
	if err = repo.Save(ctx, bm1); !errors.Is(err, domain.ErrDuplicateBookmark) {
		t.Fatalf("duplicate Save() error = %v, want %v", err, domain.ErrDuplicateBookmark)
	}

	got, err := repo.FindByID(ctx, "bm-1")
	if err != nil {
		t.Fatalf("FindByID(bm-1) error = %v", err)
	}
	if got != bm1 {
		t.Errorf("FindByID(bm-1) = %+v, want %+v", got, bm1)
	}

	if _, err = repo.FindByID(ctx, "missing"); !errors.Is(err, domain.ErrBookmarkNotFound) {
		t.Fatalf("FindByID(missing) error = %v, want %v", err, domain.ErrBookmarkNotFound)
	}

	list, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(list) != 2 || list[0].ID != "bm-1" || list[1].ID != "bm-2" {
		t.Errorf("List() = %+v, want [bm-1, bm-2]", list)
	}
}

func TestBookmarkRepository_Concurrent(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	repo := memory.NewBookmarkRepository()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	const count = 20
	var wg sync.WaitGroup
	for i := range count {
		wg.Go(func() {
			bm, err := domain.NewBookmark(
				fmt.Sprintf("bm-%02d", i),
				fmt.Sprintf("https://example.com/%d", i),
				fmt.Sprintf("Title %d", i),
				now.Add(time.Duration(i)*time.Second),
			)
			if err != nil {
				t.Errorf("NewBookmark(%d) error = %v", i, err)
				return
			}
			if err := repo.Save(ctx, bm); err != nil {
				t.Errorf("Save(%d) error = %v", i, err)
			}
			_, _ = repo.List(ctx)
		})
	}
	wg.Wait()

	list, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(list) != count {
		t.Fatalf("len(List()) = %d, want %d", len(list), count)
	}
}

func TestBookmarkRepository_CanceledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	repo := memory.NewBookmarkRepository()
	bm, err := domain.NewBookmark("bm-1", "https://example.com", "Example", time.Now())
	if err != nil {
		t.Fatalf("NewBookmark() error = %v", err)
	}

	if err := repo.Save(ctx, bm); !errors.Is(err, context.Canceled) {
		t.Errorf("Save() error = %v, want %v", err, context.Canceled)
	}
	if _, err := repo.FindByID(ctx, "bm-1"); !errors.Is(err, context.Canceled) {
		t.Errorf("FindByID() error = %v, want %v", err, context.Canceled)
	}
	if _, err := repo.List(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("List() error = %v, want %v", err, context.Canceled)
	}
}
