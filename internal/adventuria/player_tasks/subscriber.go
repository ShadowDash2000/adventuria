package player_tasks

import (
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"context"
)

type PlayerTaskCompleteFunc func(ctx context.Context) error

type PlayerTaskSubscriber interface {
	Subscribe(ctx context.Context, events *events.Events, player *model.Player, complete PlayerTaskCompleteFunc, data string) ([]event.Unsubscribe, error)
}
