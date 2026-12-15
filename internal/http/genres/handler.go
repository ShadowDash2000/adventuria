package genres

import (
	"adventuria/internal/adventuria/genres/service/view"
	"adventuria/internal/http/response"
	"context"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type genresService interface {
	GetAllByName(ctx context.Context, name string) ([]*genresview.Genre, error)
}

type Handler struct {
	genres genresService
}

func NewHandler(genres genresService) *Handler {
	return &Handler{
		genres: genres,
	}
}

func (h *Handler) GetAllByName(e *core.RequestEvent) error {
	q := e.Request.URL.Query().Get("q")

	genres, err := h.genres.GetAllByName(e.Request.Context(), q)
	if err != nil {
		return response.Error(e, err)
	}

	return response.Success(e, genresToView(genres))
}
