package delete_triggers

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/pkg/event"
	"context"
)

type ActivityDrop struct{}

func (a *ActivityDrop) Bind(_ *Context, actor *player.Actor, fn func()) event.Unsubscribe {
	return actor.Events().OnAfterDrop().BindFuncOnce(func(ctx context.Context, e *events.OnAfterDropEvent) error {
		fn()
		return e.Next()
	})
}
