package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBuildHandler_BookmarkFlow(t *testing.T) {
	t.Parallel()

	handler := buildHandler()

	createReq := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		"/bookmarks",
		bytes.NewBufferString(`{"url":"https://go.dev","title":"Go"}`),
	)
	createRec := httptest.NewRecorder()
	handler.ServeHTTP(createRec, createReq)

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
	if created.ID == "" || created.URL != "https://go.dev" || created.Title != "Go" {
		t.Fatalf("unexpected created bookmark: %+v", created)
	}

	getReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/bookmarks/"+created.ID, nil)
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /bookmarks/%s status = %d, want %d", created.ID, getRec.Code, http.StatusOK)
	}
}
