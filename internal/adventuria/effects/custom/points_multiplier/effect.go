package points_multiplier

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"context"
)

var _ effects.Effect = (*PointsMultiplier)(nil)

const Type model.EffectType = "points_multiplier"

type PointsMultiplier struct {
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

func New(info *model.EffectInfo) (*PointsMultiplier, error) {
	payload, err := NewPayloadFromJSON(info.Payload())
	if err != nil {
		return nil, err
	}

	return &PointsMultiplier{
		EffectBase: effects.NewEffectBase(info),
		payload:    payload,
	}, nil
}

func (c *PointsMultiplier) CanUse(_ context.Context, _ *player.Actor) bool {
	return true
}

func (c *PointsMultiplier) Subscribe(
	_ context.Context,
	actor *player.Actor,
	effectCtx effects.Context,
	callback effects.Callback,
) ([]event.Unsubscribe, error) {
	return []event.Unsubscribe{
		actor.Events().OnActivityDone().BindFuncWithPriority(func(ctx context.Context, e *events.OnActivityDoneEvent) error {
			e.Result.SetPoints(e.Result.Points() * c.payload.MultiplierPercent / 100)

			if e.Mode == model.EffectRunModeApply {
				callback(ctx)
			}

			return e.Next()
		}, effectCtx.Priority),
	}, nil
}
