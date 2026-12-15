package itemsview

import (
	"adventuria/internal/adventuria/model"
	"context"
)

type repository interface {
	GetByID(ctx context.Context, id string) (*Item, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Item, error)
	GetByFilter(ctx context.Context, filter Filter) ([]*Item, error)
}

type Items struct {
	repository repository
}

func NewItems(repository repository) *Items {
	return &Items{
		repository: repository,
	}
}

func (i *Items) GetByID(ctx context.Context, id string) (*Item, error) {
	return i.repository.GetByID(ctx, id)
}

func (i *Items) GetByIDs(ctx context.Context, ids []string) ([]*Item, error) {
	return i.repository.GetByIDs(ctx, ids)
}

func (i *Items) GetGlossary(ctx context.Context) ([]*Item, error) {
	return i.repository.GetByFilter(ctx, Filter{
		ExcludedItemTypes: []model.ItemType{
			model.ItemTypeDev,
			model.ItemTypeSecret,
		},
		Disabled: new(false),
	})
}
