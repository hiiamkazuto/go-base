package httpadapter_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	httpadapter "github.com/hiiamkazuto/go-base/internal/adapter/http"
	"github.com/hiiamkazuto/go-base/internal/usecase"
)

func TestNewRouter_Healthz(t *testing.T) {
	t.Parallel()

	uc := usecase.NewBookmarkUsecase(
		newFakeBookmarkRepo(),
		func() string { return "bm-1" },
		func() time.Time { return time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC) },
	)
	router := httpadapter.NewRouter(httpadapter.NewBookmarkHandler(uc))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want %d", rec.Code, http.StatusOK)
	}
}
