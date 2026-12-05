package delete_triggers

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/pkg/event"
	"context"
)

type ActivityDone struct{}

func (a *ActivityDone) Bind(_ *Context, actor *player.Actor, fn func()) event.Unsubscribe {
	return actor.Events().OnAfterDone().BindFuncOnce(func(ctx context.Context, e *events.OnAfterDoneEvent) error {
		fn()
		return e.Next()
	})
}
