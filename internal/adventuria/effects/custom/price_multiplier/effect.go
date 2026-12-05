package price_multiplier

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"context"
)

var _ effects.Effect = (*DiscountPriceDivide)(nil)

const Type model.EffectType = "price_multiplier"

type DiscountPriceDivide struct {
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

func New(info *model.EffectInfo) (*DiscountPriceDivide, error) {
	payload, err := NewPayloadFromJSON(info.Payload())
	if err != nil {
		return nil, err
	}

	return &DiscountPriceDivide{
		EffectBase: effects.NewEffectBase(info),
		payload:    payload,
	}, nil
}

func (d *DiscountPriceDivide) CanUse(_ context.Context, _ *player.Actor) bool {
	return true
}

func (d *DiscountPriceDivide) Subscribe(
	_ context.Context,
	actor *player.Actor,
	effectCtx effects.Context,
	callback effects.Callback,
) ([]event.Unsubscribe, error) {
	return []event.Unsubscribe{
		actor.Events().OnItemBuy().BindFuncWithPriority(func(ctx context.Context, e *events.OnItemBuyEvent) error {
			e.Result.SetPrice(e.Result.Price() * d.payload.MultiplierPercent / 100)

			if e.Mode == model.EffectRunModeApply {
				callback(ctx)
			}

			return e.Next()
		}, effectCtx.Priority),
	}, nil
}
