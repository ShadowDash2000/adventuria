package change_dices

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"context"
)

var _ effects.Effect = (*ChangeDices)(nil)

const Type model.EffectType = "change_dices"

type ChangeDices struct {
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

func New(info *model.EffectInfo) (*ChangeDices, error) {
	payload, err := NewPayloadFromJSON(info.Payload())
	if err != nil {
		return nil, err
	}

	return &ChangeDices{
		EffectBase: effects.NewEffectBase(info),
		payload:    payload,
	}, nil
}

func (c *ChangeDices) CanUse(_ context.Context, _ *player.Actor) bool {
	return true
}

func (c *ChangeDices) Subscribe(
	_ context.Context,
	actor *player.Actor,
	effectCtx effects.Context,
	callback effects.Callback,
) ([]event.Unsubscribe, error) {
	return []event.Unsubscribe{
		actor.Events().OnBeforeRoll().BindFuncWithPriority(func(ctx context.Context, e *events.OnBeforeRollEvent) error {
			e.Dices = c.payload.Dices()

			callback(ctx)

			return e.Next()
		}, effectCtx.Priority),
	}, nil
}
