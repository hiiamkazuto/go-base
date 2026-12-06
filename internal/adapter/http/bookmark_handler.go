package httpadapter

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/hiiamkazuto/go-base/internal/usecase"
)

const maxRequestBodyBytes = 1 << 20 // 1 MiB

// BookmarkService defines the usecase operations required by BookmarkHandler.
type BookmarkService interface {
	Create(ctx context.Context, input usecase.CreateBookmarkInput) (usecase.BookmarkOutput, error)
	Get(ctx context.Context, id string) (usecase.BookmarkOutput, error)
	List(ctx context.Context) ([]usecase.BookmarkOutput, error)
}

// BookmarkHandler exposes bookmark use cases over HTTP.
type BookmarkHandler struct {
	service BookmarkService
}

// NewBookmarkHandler creates a new BookmarkHandler.
func NewBookmarkHandler(service BookmarkService) *BookmarkHandler {
	return &BookmarkHandler{service: service}
}

// Register attaches bookmark routes to the given ServeMux.
func (h *BookmarkHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /bookmarks", h.handleCreate)
	mux.HandleFunc("GET /bookmarks", h.handleList)
	mux.HandleFunc("GET /bookmarks/{id}", h.handleGet)
}

type createBookmarkRequest struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

type bookmarkResponse struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *BookmarkHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var req createBookmarkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(r.Context(), w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	bm, err := h.service.Create(r.Context(), usecase.CreateBookmarkInput{
		URL:   req.URL,
		Title: req.Title,
	})
	if err != nil {
		writeUsecaseError(r.Context(), w, err)
		return
	}

	writeJSON(r.Context(), w, http.StatusCreated, toBookmarkResponse(bm))
}

func (h *BookmarkHandler) handleList(w http.ResponseWriter, r *http.Request) {
	bookmarks, err := h.service.List(r.Context())
	if err != nil {
		writeUsecaseError(r.Context(), w, err)
		return
	}

	resp := make([]bookmarkResponse, 0, len(bookmarks))
	for _, bm := range bookmarks {
		resp = append(resp, toBookmarkResponse(bm))
	}

	writeJSON(r.Context(), w, http.StatusOK, resp)
}

func (h *BookmarkHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	bm, err := h.service.Get(r.Context(), id)
	if err != nil {
		writeUsecaseError(r.Context(), w, err)
		return
	}

	writeJSON(r.Context(), w, http.StatusOK, toBookmarkResponse(bm))
}

func toBookmarkResponse(bm usecase.BookmarkOutput) bookmarkResponse {
	return bookmarkResponse{
		ID:        bm.ID,
		URL:       bm.URL,
		Title:     bm.Title,
		CreatedAt: bm.CreatedAt,
	}
}

func writeUsecaseError(ctx context.Context, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, usecase.ErrInvalidInput):
		writeJSON(ctx, w, http.StatusBadRequest, errorResponse{Error: "invalid request"})
	case errors.Is(err, usecase.ErrNotFound):
		writeJSON(ctx, w, http.StatusNotFound, errorResponse{Error: "bookmark not found"})
	case errors.Is(err, usecase.ErrConflict):
		writeJSON(ctx, w, http.StatusConflict, errorResponse{Error: "bookmark already exists"})
	default:
		slog.ErrorContext(ctx, "unexpected internal error", "error", err)
		writeJSON(ctx, w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
	}
}
