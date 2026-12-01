package cells

import (
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/model"
	"context"
)

type Cell interface {
	Data() *model.CellInfo
	Categories() []string
	InCategory(category string) bool
	InCategories(categories []string) bool
}

type Rollable interface {
	Cell
	Roll(ctx context.Context, events *events.Events, player *model.Player) (*model.WheelRollResult, error)
}

type ReachedContext struct {
	Moves []*model.MoveResult
}
