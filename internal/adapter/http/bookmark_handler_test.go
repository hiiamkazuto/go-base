package httpadapter_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	httpadapter "github.com/hiiamkazuto/go-base/internal/adapter/http"
	"github.com/hiiamkazuto/go-base/internal/domain"
	"github.com/hiiamkazuto/go-base/internal/usecase"
)

type fakeBookmarkRepo struct {
	items map[string]domain.Bookmark
}

func newFakeBookmarkRepo() *fakeBookmarkRepo {
	return &fakeBookmarkRepo{items: make(map[string]domain.Bookmark)}
}

func (r *fakeBookmarkRepo) Save(_ context.Context, bm domain.Bookmark) error {
	if _, exists := r.items[bm.ID]; exists {
		return domain.ErrDuplicateBookmark
	}
	r.items[bm.ID] = bm
	return nil
}

func (r *fakeBookmarkRepo) FindByID(_ context.Context, id string) (domain.Bookmark, error) {
	bm, ok := r.items[id]
	if !ok {
		return domain.Bookmark{}, domain.ErrBookmarkNotFound
	}
	return bm, nil
}

func (r *fakeBookmarkRepo) List(_ context.Context) ([]domain.Bookmark, error) {
	result := make([]domain.Bookmark, 0, len(r.items))
	for _, bm := range r.items {
		result = append(result, bm)
	}
	return result, nil
}

func newTestRoutes(t *testing.T) http.Handler {
	t.Helper()

	fixedNow := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	uc := usecase.NewBookmarkUsecase(
		newFakeBookmarkRepo(),
		func() string { return "bm-1" },
		func() time.Time { return fixedNow },
	)
	return httpadapter.NewRouter(httpadapter.NewBookmarkHandler(uc))
}

func TestBookmarkHandler(t *testing.T) {
	t.Parallel()

	t.Run("healthz", func(t *testing.T) {
		t.Parallel()

		routes := newTestRoutes(t)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil)
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("create invalid json", func(t *testing.T) {
		t.Parallel()

		routes := newTestRoutes(t)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/bookmarks", bytes.NewBufferString("{bad"))
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("create invalid url", func(t *testing.T) {
		t.Parallel()

		routes := newTestRoutes(t)
		body := `{"url":"ftp://example.com","title":"Invalid"}`
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/bookmarks", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("create get and list", func(t *testing.T) {
		t.Parallel()

		routes := newTestRoutes(t)
		body := `{"url":"https://go.dev","title":"Go"}`
		createReq := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/bookmarks", bytes.NewBufferString(body))
		createRec := httptest.NewRecorder()
		routes.ServeHTTP(createRec, createReq)

		if createRec.Code != http.StatusCreated {
			t.Fatalf("POST /bookmarks status = %d, want %d", createRec.Code, http.StatusCreated)
		}

		var created struct {
			ID    string `json:"id"`
			URL   string `json:"url"`
			Title string `json:"title"`
		}
		if err := json.NewDecoder(createRec.Body).Decode(&created); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if created.ID != "bm-1" || created.URL != "https://go.dev" || created.Title != "Go" {
			t.Errorf("unexpected created bookmark: %+v", created)
		}

		getReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/bookmarks/bm-1", nil)
		getRec := httptest.NewRecorder()
		routes.ServeHTTP(getRec, getReq)
		if getRec.Code != http.StatusOK {
			t.Fatalf("GET /bookmarks/bm-1 status = %d, want %d", getRec.Code, http.StatusOK)
		}

		listReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/bookmarks", nil)
		listRec := httptest.NewRecorder()
		routes.ServeHTTP(listRec, listReq)
		if listRec.Code != http.StatusOK {
			t.Fatalf("GET /bookmarks status = %d, want %d", listRec.Code, http.StatusOK)
		}
	})

	t.Run("get not found", func(t *testing.T) {
		t.Parallel()

		routes := newTestRoutes(t)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/bookmarks/unknown", nil)
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})
}
