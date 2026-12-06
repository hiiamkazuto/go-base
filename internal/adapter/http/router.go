// Package httpadapter provides HTTP transport adapters for application use cases.
package httpadapter

import "net/http"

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
	return mux
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(r.Context(), w, http.StatusOK, map[string]string{"status": "ok"})
}
