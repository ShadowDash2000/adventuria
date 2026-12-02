package repository

import (
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/pbrealtime"
	"adventuria/pkg/pbtransaction"
	"context"
	"fmt"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type Notify struct {
	pb core.App
}

func NewRepositoryNotify(pb core.App) *Notify {
	return &Notify{pb: pb}
}

func (n *Notify) ItemReceivedNotify(ctx context.Context, item *model.Item, playerId string) error {
	pbtransaction.AfterCommit(ctx, n.pb, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
		defer cancel()

		_ = pbrealtime.Notify(ctx, n.pb, fmt.Sprintf("item_received#%s", playerId), struct {
			Name string         `json:"name"`
			Type model.ItemType `json:"type"`
		}{
			Name: item.Name(),
			Type: item.Type(),
		})
	})

	return nil
}
