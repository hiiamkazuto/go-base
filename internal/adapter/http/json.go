package httpadapter

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

const maxRequestBodyBytes = 1 << 20 // 1 MiB

func decodeJSON[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var payload T
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		var zero T
		return zero, err
	}
	return payload, nil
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
