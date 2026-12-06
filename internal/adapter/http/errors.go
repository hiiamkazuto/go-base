package httpadapter

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/hiiamkazuto/go-base/internal/usecase"
)

type errorResponse struct {
	Error string `json:"error"`
}

// writeUsecaseError maps usecase boundary errors to HTTP responses using generic messages
// to avoid leaking internal error details to clients.
func writeUsecaseError(ctx context.Context, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, usecase.ErrInvalidInput):
		writeJSON(ctx, w, http.StatusBadRequest, errorResponse{Error: "invalid request"})
	case errors.Is(err, usecase.ErrNotFound):
		writeJSON(ctx, w, http.StatusNotFound, errorResponse{Error: "resource not found"})
	case errors.Is(err, usecase.ErrConflict):
		writeJSON(ctx, w, http.StatusConflict, errorResponse{Error: "resource already exists"})
	default:
		slog.ErrorContext(ctx, "unexpected internal error", "error", err)
		writeJSON(ctx, w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
	}
}
