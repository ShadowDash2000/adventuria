package delete_triggers

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/pkg/event"
	"context"
)

type ItemUse struct{}

func (i *ItemUse) Bind(ctx *Context, actor *player.Actor, fn func()) event.Unsubscribe {
	return actor.Events().
		OnAfterItemUse(ctx.InventoryId()).
		BindFunc(func(ctx context.Context, e *events.OnAfterItemUseEvent) error {
			fn()
			return e.Next()
		})
}
