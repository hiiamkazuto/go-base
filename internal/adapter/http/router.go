// Package httpadapter provides HTTP transport adapters for application use cases.
package httpadapter

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

// NewRouter builds the root HTTP handler with system and resource routes registered.
func NewRouter(bookmarkHandler *BookmarkHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth)
	bookmarkHandler.Register(mux)
	return mux
}

type errorResponse struct {
	Error string `json:"error"`
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(r.Context(), w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(ctx context.Context, w http.ResponseWriter, status int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		slog.ErrorContext(ctx, "failed to marshal JSON response", "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		slog.ErrorContext(ctx, "failed to write HTTP response", "error", err)
	}
}
