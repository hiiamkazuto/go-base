// Package httpadapter provides HTTP transport adapters for application use cases.
package httpadapter

import (
	"context"
	"log/slog"
	"net/http"
)

// RouteRegistrar registers a group of HTTP routes onto a ServeMux.
type RouteRegistrar interface {
	Register(mux *http.ServeMux)
}

// NewRouter builds the root HTTP handler with system and resource routes registered.
func NewRouter(registrars ...RouteRegistrar) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth)
	for _, r := range registrars {
		r.Register(mux)
	}
	return recoverPanic(mux)
}

func recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func(ctx context.Context) {
			if rec := recover(); rec != nil {
				slog.ErrorContext(ctx, "panic recovered", "panic", rec)
				writeJSON(ctx, w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
			}
		}(r.Context())
		next.ServeHTTP(w, r)
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(r.Context(), w, http.StatusOK, map[string]string{"status": "ok"})
}
