package httpadapter_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	httpadapter "github.com/hiiamkazuto/go-base/internal/adapter/http"
)

type stubRegistrar struct{}

func (stubRegistrar) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
}

func TestNewRouter_Healthz(t *testing.T) {
	t.Parallel()

	router := httpadapter.NewRouter()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestNewRouter_RegistersRoutes(t *testing.T) {
	t.Parallel()

	router := httpadapter.NewRouter(stubRegistrar{})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ping", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("GET /ping status = %d, want %d", rec.Code, http.StatusNoContent)
	}
}
