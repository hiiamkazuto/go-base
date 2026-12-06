package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	httpadapter "github.com/hiiamkazuto/go-base/internal/adapter/http"
	"github.com/hiiamkazuto/go-base/internal/infra/memory"
	"github.com/hiiamkazuto/go-base/internal/usecase"
)

// buildHandler wires concrete dependencies and returns the root HTTP handler.
func buildHandler() http.Handler {
	repo := memory.NewBookmarkRepository()
	uc := usecase.NewBookmarkUsecase(repo, generateID, time.Now)
	bookmarkHandler := httpadapter.NewBookmarkHandler(uc)
	return httpadapter.NewRouter(bookmarkHandler)
}

func generateID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return time.Now().UTC().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(b[:])
}
