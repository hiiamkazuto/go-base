package httpadapter_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	httpadapter "github.com/hiiamkazuto/go-base/internal/adapter/http"
	"github.com/hiiamkazuto/go-base/internal/usecase"
)

type stubBookmarkService struct {
	items     map[string]usecase.BookmarkOutput
	createErr error
	listErr   error
}

func newStubBookmarkService() *stubBookmarkService {
	return &stubBookmarkService{items: make(map[string]usecase.BookmarkOutput)}
}

func (s *stubBookmarkService) Create(_ context.Context, input usecase.CreateBookmarkInput) (usecase.BookmarkOutput, error) {
	if s.createErr != nil {
		return usecase.BookmarkOutput{}, s.createErr
	}
	if !strings.HasPrefix(input.URL, "http://") && !strings.HasPrefix(input.URL, "https://") {
		return usecase.BookmarkOutput{}, usecase.ErrInvalidInput
	}
	bm := usecase.BookmarkOutput{
		ID:        "bm-1",
		URL:       input.URL,
		Title:     input.Title,
		CreatedAt: time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC),
	}
	if _, exists := s.items[bm.ID]; exists {
		return usecase.BookmarkOutput{}, usecase.ErrConflict
	}
	s.items[bm.ID] = bm
	return bm, nil
}

func (s *stubBookmarkService) Get(_ context.Context, id string) (usecase.BookmarkOutput, error) {
	bm, ok := s.items[id]
	if !ok {
		return usecase.BookmarkOutput{}, usecase.ErrNotFound
	}
	return bm, nil
}

func (s *stubBookmarkService) List(_ context.Context) ([]usecase.BookmarkOutput, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	result := make([]usecase.BookmarkOutput, 0, len(s.items))
	for _, bm := range s.items {
		result = append(result, bm)
	}
	return result, nil
}

func newTestBookmarkMux(t *testing.T) http.Handler {
	t.Helper()

	mux := http.NewServeMux()
	httpadapter.NewBookmarkHandler(newStubBookmarkService()).Register(mux)
	return mux
}

func TestBookmarkHandler(t *testing.T) {
	t.Parallel()

	t.Run("create invalid json", func(t *testing.T) {
		t.Parallel()

		routes := newTestBookmarkMux(t)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/bookmarks", bytes.NewBufferString("{bad"))
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("create invalid url", func(t *testing.T) {
		t.Parallel()

		routes := newTestBookmarkMux(t)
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

		routes := newTestBookmarkMux(t)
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

		routes := newTestBookmarkMux(t)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/bookmarks/unknown", nil)
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("create trailing json", func(t *testing.T) {
		t.Parallel()

		routes := newTestBookmarkMux(t)
		body := `{"url":"https://go.dev","title":"Go"}{"extra":1}`
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/bookmarks", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("create body too large", func(t *testing.T) {
		t.Parallel()

		routes := newTestBookmarkMux(t)
		body := `{"url":"https://go.dev","title":"` + strings.Repeat("a", 1<<20) + `"}`
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/bookmarks", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, req)

		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
		}
	})

	t.Run("create conflict", func(t *testing.T) {
		t.Parallel()

		routes := newTestBookmarkMux(t)
		body := `{"url":"https://go.dev","title":"Go"}`

		firstRec := httptest.NewRecorder()
		routes.ServeHTTP(firstRec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/bookmarks", bytes.NewBufferString(body)))
		if firstRec.Code != http.StatusCreated {
			t.Fatalf("first status = %d, want %d", firstRec.Code, http.StatusCreated)
		}

		secondRec := httptest.NewRecorder()
		routes.ServeHTTP(secondRec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/bookmarks", bytes.NewBufferString(body)))
		if secondRec.Code != http.StatusConflict {
			t.Fatalf("second status = %d, want %d", secondRec.Code, http.StatusConflict)
		}
	})

	t.Run("create internal error", func(t *testing.T) {
		t.Parallel()

		svc := newStubBookmarkService()
		svc.createErr = errors.New("unexpected failure")
		mux := http.NewServeMux()
		httpadapter.NewBookmarkHandler(svc).Register(mux)

		body := `{"url":"https://go.dev","title":"Go"}`
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/bookmarks", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})

	t.Run("list internal error", func(t *testing.T) {
		t.Parallel()

		svc := newStubBookmarkService()
		svc.listErr = errors.New("storage failure")
		mux := http.NewServeMux()
		httpadapter.NewBookmarkHandler(svc).Register(mux)

		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/bookmarks", nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}
