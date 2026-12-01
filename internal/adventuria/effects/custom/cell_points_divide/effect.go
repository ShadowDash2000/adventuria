package cell_points_divide

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"context"
)

var _ effects.Effect = (*CellPointsDivide)(nil)

const Type model.EffectType = "cell_points_divide"

type CellPointsDivide struct {
	effects.EffectBase
	payload Payload
}

func NewDef() effects.EffectDef {
	return effects.NewEffectDef(
		Type,
		func(effect *model.EffectInfo) (effects.Effect, error) {
			return New(effect)
		},
	)
}

func New(info *model.EffectInfo) (*CellPointsDivide, error) {
	payload, err := NewPayloadFromJSON(info.Payload())
	if err != nil {
		return nil, err
	}

	return &CellPointsDivide{
		EffectBase: effects.NewEffectBase(info),
		payload:    payload,
	}, nil
}

func (c *CellPointsDivide) CanUse(_ context.Context, _ *player.Actor) bool {
	return true
}

func (c *CellPointsDivide) Subscribe(
	_ context.Context,
	actor *player.Actor,
	effectCtx effects.Context,
	callback effects.Callback,
) ([]event.Unsubscribe, error) {
	return []event.Unsubscribe{
		actor.Events().OnActivityDone().BindFuncWithPriority(func(ctx context.Context, e *events.OnActivityDoneEvent) error {
			e.Result.SetPoints(e.Result.Points() / c.payload.Divider)

			if e.Mode == model.EffectRunModeApply {
				callback(ctx)
			}

			return e.Next()
		}, effectCtx.Priority),
		actor.Events().OnAfterApplyMovement().BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterApplyMovementEvent) error {
			callback(ctx)
			return e.Next()
		}, effectCtx.Priority),
	}, nil
}
