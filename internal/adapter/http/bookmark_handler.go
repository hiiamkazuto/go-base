// Package httpadapter provides HTTP transport adapters for application use cases.
package httpadapter

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/hiiamkazuto/go-base/internal/domain"
	"github.com/hiiamkazuto/go-base/internal/usecase"
)

// BookmarkHandler exposes bookmark use cases over HTTP.
type BookmarkHandler struct {
	usecase *usecase.BookmarkUsecase
}

// NewBookmarkHandler creates a new BookmarkHandler.
func NewBookmarkHandler(uc *usecase.BookmarkUsecase) *BookmarkHandler {
	return &BookmarkHandler{usecase: uc}
}

// Routes returns an http.Handler with all bookmark routes registered.
func (h *BookmarkHandler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.handleHealth)
	mux.HandleFunc("POST /bookmarks", h.handleCreate)
	mux.HandleFunc("GET /bookmarks", h.handleList)
	mux.HandleFunc("GET /bookmarks/{id}", h.handleGet)
	return mux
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

type errorResponse struct {
	Error string `json:"error"`
}

func (h *BookmarkHandler) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(r.Context(), w, http.StatusOK, map[string]string{"status": "ok"})
}

const maxRequestBodyBytes = 1 << 20 // 1 MiB

func (h *BookmarkHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var req createBookmarkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(r.Context(), w, http.StatusBadRequest, errorResponse{Error: "invalid request body"})
		return
	}

	bm, err := h.usecase.Create(r.Context(), usecase.CreateBookmarkInput{
		URL:   req.URL,
		Title: req.Title,
	})
	if err != nil {
		writeDomainError(r.Context(), w, err)
		return
	}

	writeJSON(r.Context(), w, http.StatusCreated, toBookmarkResponse(bm))
}

func (h *BookmarkHandler) handleList(w http.ResponseWriter, r *http.Request) {
	bookmarks, err := h.usecase.List(r.Context())
	if err != nil {
		writeDomainError(r.Context(), w, err)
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
	bm, err := h.usecase.Get(r.Context(), id)
	if err != nil {
		writeDomainError(r.Context(), w, err)
		return
	}

	writeJSON(r.Context(), w, http.StatusOK, toBookmarkResponse(bm))
}

func toBookmarkResponse(bm domain.Bookmark) bookmarkResponse {
	return bookmarkResponse{
		ID:        bm.ID,
		URL:       bm.URL,
		Title:     bm.Title,
		CreatedAt: bm.CreatedAt,
	}
}

func writeDomainError(ctx context.Context, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidBookmarkID),
		errors.Is(err, domain.ErrInvalidURL),
		errors.Is(err, domain.ErrInvalidTitle):
		writeJSON(ctx, w, http.StatusBadRequest, errorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrBookmarkNotFound):
		writeJSON(ctx, w, http.StatusNotFound, errorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrDuplicateBookmark):
		writeJSON(ctx, w, http.StatusConflict, errorResponse{Error: err.Error()})
	default:
		slog.ErrorContext(ctx, "unexpected internal error", "error", err)
		writeJSON(ctx, w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
	}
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
