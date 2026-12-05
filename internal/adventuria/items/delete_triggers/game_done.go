package delete_triggers

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"context"
)

type GameDone struct{}

func (g *GameDone) Bind(_ *Context, actor *player.Actor, fn func()) event.Unsubscribe {
	return actor.Events().OnAfterDone().BindFuncOnce(func(ctx context.Context, e *events.OnAfterDoneEvent) error {
		if filter := actor.Player().LastAction().State().ActivityFilter; filter != nil {
			if filter.Type == model.ActivityTypeGame {
				fn()
			}
		}

		return e.Next()
	})
}
