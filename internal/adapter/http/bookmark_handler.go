package httpadapter

import (
	"context"
	"net/http"
	"time"

	"github.com/hiiamkazuto/go-base/internal/usecase"
)

type BookmarkService interface {
	Create(ctx context.Context, input usecase.CreateBookmarkInput) (usecase.BookmarkOutput, error)
	Get(ctx context.Context, id string) (usecase.BookmarkOutput, error)
	List(ctx context.Context) ([]usecase.BookmarkOutput, error)
}

type BookmarkHandler struct {
	service BookmarkService
}

func NewBookmarkHandler(service BookmarkService) *BookmarkHandler {
	return &BookmarkHandler{service: service}
}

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
	req, err := decodeJSON[createBookmarkRequest](w, r)
	if err != nil {
		writeDecodeError(r.Context(), w, err)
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
