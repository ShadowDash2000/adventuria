package refill_energy_full

import (
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_actions/custom/energy_refill"
	"context"
)

func CalculateResult(
	ctx context.Context,
	playerEvents *events.Events,
	progress *model.PlayerProgress,
	energyRefill *energy_refill.EnergyRefill,
	mode model.EffectRunMode,
) (*events.FullEnergyRefillResult, error) {
	onFullEnergyRefill := &events.OnFullEnergyRefillEvent{
		Mode: mode,
		Result: events.NewFullEnergyRefillResult(
			energyRefill.RefillAmountPrice(progress.MaxEnergyLimit() - progress.Energy()),
		),
	}
	err := playerEvents.OnFullEnergyRefill().Trigger(ctx, onFullEnergyRefill)
	if err != nil {
		return nil, err
	}

	return onFullEnergyRefill.Result, nil
}
