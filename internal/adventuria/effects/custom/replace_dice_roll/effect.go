package replace_dice_roll

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"context"
)

var _ effects.Effect = (*ReplaceDiceRoll)(nil)

const Type model.EffectType = "replace_dice_roll"

type ReplaceDiceRoll struct {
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

func New(info *model.EffectInfo) (*ReplaceDiceRoll, error) {
	payload, err := NewPayloadFromJSON(info.Payload())
	if err != nil {
		return nil, err
	}

	return &ReplaceDiceRoll{
		EffectBase: effects.NewEffectBase(info),
		payload:    payload,
	}, nil
}

func (r *ReplaceDiceRoll) CanUse(_ context.Context, _ *player.Actor) bool {
	return true
}

func (r *ReplaceDiceRoll) Subscribe(
	_ context.Context,
	actor *player.Actor,
	effectCtx effects.Context,
	callback effects.Callback,
) ([]event.Unsubscribe, error) {
	return []event.Unsubscribe{
		actor.Events().OnBeforeRollMove().BindFuncWithPriority(func(ctx context.Context, e *events.OnBeforeRollMoveEvent) error {
			e.N = r.payload.Roll

			callback(ctx)

			return e.Next()
		}, effectCtx.Priority),
	}, nil
}
