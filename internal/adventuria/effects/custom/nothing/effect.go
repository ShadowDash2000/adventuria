package nothing

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/cells"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"context"
)

type cellsService interface {
	GetByPlayerWrapped(ctx context.Context, player *model.Player) (cells.Cell, error)
}

var _ effects.Effect = (*Nothing)(nil)

const Type model.EffectType = "nothing"

type Nothing struct {
	effects.EffectBase
	payload Payload
	cells   cellsService
}

func NewDef(cells cellsService) effects.EffectDef {
	return effects.NewEffectDef(
		Type,
		func(effect *model.EffectInfo) (effects.Effect, error) {
			return New(cells, effect)
		},
	)
}

func New(cells cellsService, info *model.EffectInfo) (*Nothing, error) {
	payload, err := NewPayloadFromJSON(info.Payload())
	if err != nil {
		return nil, err
	}

	return &Nothing{
		EffectBase: effects.NewEffectBase(info),
		payload:    payload,
		cells:      cells,
	}, nil
}

func (n *Nothing) CanUse(_ context.Context, _ *player.Actor) bool {
	return true
}

func (n *Nothing) Subscribe(
	_ context.Context,
	actor *player.Actor,
	effectCtx effects.Context,
	callback effects.Callback,
) ([]event.Unsubscribe, error) {
	switch n.payload.UseType {
	case UseTypeAfterItemAdd:
		return []event.Unsubscribe{
			actor.Events().OnAfterItemAdd().BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterItemAddEvent) error {
				if e.Item.Inventory().ID() == effectCtx.InvItemID {
					callback(ctx)
				}
				return e.Next()
			}, effectCtx.Priority),
		}, nil
	case UseTypeAfterItemUse:
		return []event.Unsubscribe{
			actor.Events().OnAfterItemUse(effectCtx.InvItemID).BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterItemUseEvent) error {
				callback(ctx)
				return e.Next()
			}, effectCtx.Priority),
		}, nil
	case UseTypeBeforeGameDone:
		return []event.Unsubscribe{
			actor.Events().OnActivityDone().BindFuncWithPriority(func(ctx context.Context, e *events.OnActivityDoneEvent) error {
				currentCell, err := n.cells.GetByPlayerWrapped(ctx, actor.Player())
				if err != nil {
					return err
				}

				if !currentCell.InCategories([]string{"activity", "game"}) {
					return e.Next()
				}

				if e.Mode == model.EffectRunModeApply {
					callback(ctx)
				}

				return e.Next()
			}, effectCtx.Priority),
		}, nil
	}
	return nil, nil
}
