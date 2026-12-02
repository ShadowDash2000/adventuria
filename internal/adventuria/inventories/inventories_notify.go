package inventories

import (
	"adventuria/internal/adventuria/model"
	"context"
)

type repositoryNotify interface {
	ItemReceivedNotify(ctx context.Context, item *model.Item, playerId string) error
}

type Notify struct {
	repository repositoryNotify
}

func NewInventoriesNotify(repository repositoryNotify) *Notify {
	return &Notify{
		repository: repository,
	}
}

func (n *Notify) ItemReceivedNotify(ctx context.Context, item *model.Item, playerId string) error {
	return n.repository.ItemReceivedNotify(ctx, item, playerId)
}
