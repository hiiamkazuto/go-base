package main

import (
	"crypto/rand"
	"net/http"
	"time"

	httpadapter "github.com/hiiamkazuto/go-base/internal/adapter/http"
	"github.com/hiiamkazuto/go-base/internal/infra/memory"
	"github.com/hiiamkazuto/go-base/internal/usecase"
)

// buildHandler wires concrete dependencies and returns the root HTTP handler.
func buildHandler() http.Handler {
	repo := memory.NewBookmarkRepository()
	uc := usecase.NewBookmarkUsecase(repo, rand.Text, time.Now)
	bookmarkHandler := httpadapter.NewBookmarkHandler(uc)
	return httpadapter.NewRouter(bookmarkHandler)
}
