package httpadapter_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	httpadapter "github.com/hiiamkazuto/go-base/internal/adapter/http"
)

func TestNewRouter_Healthz(t *testing.T) {
	t.Parallel()

	router := httpadapter.NewRouter(httpadapter.NewBookmarkHandler(newStubBookmarkService()))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want %d", rec.Code, http.StatusOK)
	}
}
