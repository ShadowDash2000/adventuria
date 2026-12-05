package delete_triggers

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/pkg/event"
	"context"
)

type Movement struct{}

func (m *Movement) Bind(_ *Context, actor *player.Actor, fn func()) event.Unsubscribe {
	return actor.Events().OnAfterApplyMovement().BindFunc(func(ctx context.Context, e *events.OnAfterApplyMovementEvent) error {
		fn()
		return e.Next()
	})
}
