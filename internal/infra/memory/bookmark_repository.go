package memory

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"github.com/hiiamkazuto/go-base/internal/domain"
)

type BookmarkRepository struct {
	mu    sync.RWMutex
	items map[string]domain.Bookmark
}

func NewBookmarkRepository() *BookmarkRepository {
	return &BookmarkRepository{
		items: make(map[string]domain.Bookmark),
	}
}

func (r *BookmarkRepository) Save(ctx context.Context, bookmark domain.Bookmark) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[bookmark.ID]; exists {
		return domain.ErrDuplicateBookmark
	}
	r.items[bookmark.ID] = bookmark
	return nil
}

func (r *BookmarkRepository) FindByID(ctx context.Context, id string) (domain.Bookmark, error) {
	if err := ctx.Err(); err != nil {
		return domain.Bookmark{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	bookmark, ok := r.items[id]
	if !ok {
		return domain.Bookmark{}, domain.ErrBookmarkNotFound
	}
	return bookmark, nil
}

func (r *BookmarkRepository) List(ctx context.Context) ([]domain.Bookmark, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Bookmark, 0, len(r.items))
	for _, bookmark := range r.items {
		result = append(result, bookmark)
	}

	slices.SortFunc(result, func(a, b domain.Bookmark) int {
		return cmp.Or(
			a.CreatedAt.Compare(b.CreatedAt),
			cmp.Compare(a.ID, b.ID),
		)
	})

	return result, nil
}
