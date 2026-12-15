package items

import (
	"adventuria/internal/adventuria/items/service/view"
	"adventuria/internal/http/response"
	"context"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type items interface {
	GetByID(ctx context.Context, id string) (*itemsview.Item, error)
	GetGlossary(context.Context) ([]*itemsview.Item, error)
}

type Handler struct {
	items items
}

func NewHandler(items items) *Handler {
	return &Handler{
		items: items,
	}
}

func (h *Handler) GetByID(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")

	item, err := h.items.GetByID(e.Request.Context(), id)
	if err != nil {
		return response.Error(e, err)
	}

	return response.Success(e, itemToView(item))
}

func (h *Handler) GetGlossary(e *core.RequestEvent) error {
	items, err := h.items.GetGlossary(e.Request.Context())
	if err != nil {
		return response.Error(e, err)
	}

	return response.Success(e, itemsToView(items))
}
