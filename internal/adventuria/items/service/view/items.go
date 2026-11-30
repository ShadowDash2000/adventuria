package view

import (
	"context"
)

type repository interface {
	GetByIDs(ctx context.Context, ids []string) ([]*Item, error)
}

type Items struct {
	repository repository
}

func NewItems(repository repository) *Items {
	return &Items{
		repository: repository,
	}
}

func (i *Items) GetByIDs(ctx context.Context, ids []string) ([]*Item, error) {
	return i.repository.GetByIDs(ctx, ids)
}
