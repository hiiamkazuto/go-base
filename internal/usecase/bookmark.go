package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/hiiamkazuto/go-base/internal/domain"
)

type CreateBookmarkInput struct {
	URL   string
	Title string
}

type BookmarkOutput struct {
	ID        string
	URL       string
	Title     string
	CreatedAt time.Time
}

type BookmarkUsecase struct {
	repo  domain.BookmarkRepository
	newID func() string
	now   func() time.Time
}

func NewBookmarkUsecase(
	repo domain.BookmarkRepository,
	newID func() string,
	now func() time.Time,
) *BookmarkUsecase {
	return &BookmarkUsecase{
		repo:  repo,
		newID: newID,
		now:   now,
	}
}

func (u *BookmarkUsecase) Create(ctx context.Context, input CreateBookmarkInput) (BookmarkOutput, error) {
	bookmark, err := domain.NewBookmark(u.newID(), input.URL, input.Title, u.now())
	if err != nil {
		return BookmarkOutput{}, mapDomainError("create bookmark", err)
	}

	if err := u.repo.Save(ctx, bookmark); err != nil {
		return BookmarkOutput{}, mapDomainError("save bookmark", err)
	}

	return toBookmarkOutput(bookmark), nil
}

func (u *BookmarkUsecase) Get(ctx context.Context, id string) (BookmarkOutput, error) {
	bookmark, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return BookmarkOutput{}, mapDomainError(fmt.Sprintf("get bookmark %q", id), err)
	}

	return toBookmarkOutput(bookmark), nil
}

func (u *BookmarkUsecase) List(ctx context.Context) ([]BookmarkOutput, error) {
	bookmarks, err := u.repo.List(ctx)
	if err != nil {
		return nil, mapDomainError("list bookmarks", err)
	}

	outputs := make([]BookmarkOutput, 0, len(bookmarks))
	for _, bookmark := range bookmarks {
		outputs = append(outputs, toBookmarkOutput(bookmark))
	}

	return outputs, nil
}

func toBookmarkOutput(bookmark domain.Bookmark) BookmarkOutput {
	return BookmarkOutput{
		ID:        bookmark.ID,
		URL:       bookmark.URL,
		Title:     bookmark.Title,
		CreatedAt: bookmark.CreatedAt,
	}
}
