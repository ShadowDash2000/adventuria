package balance_change

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"context"
)

var _ effects.Effect = (*BalanceChange)(nil)

const Type model.EffectType = "balance_change"

type BalanceChange struct {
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

func New(info *model.EffectInfo) (*BalanceChange, error) {
	payload, err := NewPayloadFromJSON(info.Payload())
	if err != nil {
		return nil, err
	}

	return &BalanceChange{
		EffectBase: effects.NewEffectBase(info),
		payload:    payload,
	}, nil
}

func (b *BalanceChange) CanUse(_ context.Context, _ *player.Actor) bool {
	return true
}

func (b *BalanceChange) Subscribe(
	_ context.Context,
	actor *player.Actor,
	effectCtx effects.Context,
	callback effects.Callback,
) ([]event.Unsubscribe, error) {
	return []event.Unsubscribe{
		actor.Events().OnAfterItemAdd().BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterItemAddEvent) error {
			if e.Item.Inventory().ID() != effectCtx.InvItemID {
				return e.Next()
			}

			err := actor.Player().Progress().BalanceChange(*b.payload.Amount)
			if err != nil {
				return err
			}

			callback(ctx)

			return e.Next()
		}, effectCtx.Priority),
	}, nil
}
