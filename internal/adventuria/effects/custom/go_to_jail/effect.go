package go_to_jail

import (
	"adventuria/internal/adventuria/actions"
	"adventuria/internal/adventuria/board/actors"
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/cells"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"context"
)

type actionsService interface {
	CanDo(ctx context.Context, actor *player.Actor, t model.ActionType) bool
}

type boardService interface {
	MoveToClosestCellType(ctx context.Context, actor actors.Actor, cellType model.CellType) ([]*model.MoveResult, error)
}

var _ effects.Effect = (*GoToJail)(nil)

const Type model.EffectType = "go_to_jail"

type GoToJail struct {
	payload Payload
	effects.EffectBase
	actions actionsService
	board   boardService
}

func NewDef(actions actionsService, board boardService) effects.EffectDef {
	return effects.NewEffectDef(
		Type,
		func(effect *model.EffectInfo) (effects.Effect, error) {
			return New(actions, board, effect)
		},
	)
}

func New(actions actionsService, board boardService, info *model.EffectInfo) (*GoToJail, error) {
	payload, err := NewPayloadFromJSON(info.Payload())
	if err != nil {
		return nil, err
	}

	return &GoToJail{
		EffectBase: effects.NewEffectBase(info),
		payload:    payload,
		actions:    actions,
		board:      board,
	}, nil
}

func (g *GoToJail) CanUse(ctx context.Context, actor *player.Actor) bool {
	canRollWheel := g.actions.CanDo(ctx, actor, actions.ActionTypeRollWheel)
	if canRollWheel {
		return false
	}

	canDone := g.actions.CanDo(ctx, actor, actions.ActionTypeDone)
	canDrop := g.actions.CanDo(ctx, actor, actions.ActionTypeDrop)

	if canDone && !canDrop {
		return false
	}

	return true
}

func (g *GoToJail) Subscribe(
	_ context.Context,
	actor *player.Actor,
	effectCtx effects.Context,
	callback effects.Callback,
) ([]event.Unsubscribe, error) {
	switch g.payload.UseType {
	case UseTypeAfterItemAdd:
		return []event.Unsubscribe{
			actor.Events().OnAfterItemAdd().BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterItemAddEvent) error {
				if e.Item.Inventory().ID() != effectCtx.InvItemID {
					return e.Next()
				}

				err := g.tryToApplyEffect(ctx, actor)
				if err != nil {
					return err
				}

				callback(ctx)

				return e.Next()
			}, effectCtx.Priority),
		}, nil
	case UseTypeAfterItemUse:
		return []event.Unsubscribe{
			actor.Events().OnAfterItemUse(effectCtx.InvItemID).BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterItemUseEvent) error {
				err := g.tryToApplyEffect(ctx, actor)
				if err != nil {
					return err
				}

				callback(ctx)

				return e.Next()
			}, effectCtx.Priority),
		}, nil
	}
	return nil, nil
}

func (g *GoToJail) tryToApplyEffect(ctx context.Context, actor *player.Actor) error {
	actor.Player().Progress().SetIsInJail(true)

	_, err := g.board.MoveToClosestCellType(ctx, actor, cells.CellTypeJail)
	return err
}
