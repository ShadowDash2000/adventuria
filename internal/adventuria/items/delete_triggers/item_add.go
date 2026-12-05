package delete_triggers

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/pkg/event"
	"context"
)

type ItemAdd struct{}

func (i *ItemAdd) Bind(ctx *Context, actor *player.Actor, fn func()) event.Unsubscribe {
	return actor.Events().
		OnAfterItemAdd(ctx.InventoryId()).
		BindFunc(func(ctx context.Context, e *events.OnAfterItemAddEvent) error {
			fn()
			return e.Next()
		})
}
