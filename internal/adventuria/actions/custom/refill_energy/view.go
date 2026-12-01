package refill_energy

import (
	"adventuria/internal/adventuria/actions"
	"adventuria/internal/adventuria/actions/custom/refill_energy_full"
	"adventuria/internal/adventuria/actions/custom/refill_energy_partial"
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_actions/custom/energy_refill"
	"context"
)

var _ actions.View = (*RefillEnergy)(nil)

func (r *RefillEnergy) GetView(ctx context.Context, actor *player.Actor) (any, error) {
	energyRefillEntry, ok := actor.Player().Actions().Get[*energy_refill.EnergyRefill](energy_refill.PlayerActionType)
	if !ok {
		return nil, errs.ErrNoActiveEnergyRefill
	}

	energyRefillAction := energyRefillEntry.Action()

	partialRefillResult, err := refill_energy_partial.CalculateResult(ctx, actor.Events(), energyRefillAction, model.EffectRunModePreview)
	if err != nil {
		return nil, err
	}

	fullRefillResult, err := refill_energy_full.CalculateResult(ctx, actor.Events(), actor.Player().Progress(), energyRefillAction, model.EffectRunModePreview)
	if err != nil {
		return nil, err
	}

	return struct {
		PartialRefillAmount int `json:"partial_refill_amount"`
		PartialRefillPrice  int `json:"partial_refill_price"`
		FullRefillPrice     int `json:"full_refill_price"`
	}{
		PartialRefillAmount: partialRefillResult.Amount(),
		PartialRefillPrice:  partialRefillResult.Price(),
		FullRefillPrice:     fullRefillResult.Price(),
	}, nil
}
