package refill_energy_partial

import (
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_actions/custom/energy_refill"
	"context"
)

func CalculateResult(
	ctx context.Context,
	playerEvents *events.Events,
	energyRefill *energy_refill.EnergyRefill,
	mode model.EffectRunMode,
) (*events.PartialEnergyRefillResult, error) {
	onPartialEnergyRefill := &events.OnPartialEnergyRefillEvent{
		Mode: mode,
		Result: events.NewPartialEnergyRefillResult(events.PartialEnergyResultCreate{
			Price:  energyRefill.PartialRefillPrice(),
			Amount: energyRefill.PartialRefillAmount(),
		}),
	}
	err := playerEvents.OnPartialEnergyRefill().Trigger(ctx, onPartialEnergyRefill)
	if err != nil {
		return nil, err
	}

	return onPartialEnergyRefill.Result, nil
}
