package refill_energy_full

import (
	"adventuria/internal/adventuria/actions"
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_actions/custom/energy_refill"
	"context"
)

var _ actions.Action = (*RefillEnergyFull)(nil)

const Type model.ActionType = "refill_energy_full"

type RefillEnergyFull struct {
	actions.ActionBase
}

func NewDef() actions.ActionDef {
	return actions.NewAction(
		Type,
		func() actions.Action {
			return &RefillEnergyFull{
				ActionBase: actions.NewActionBase(Type),
			}
		},
	)
}

func (r *RefillEnergyFull) CanDo(_ context.Context, actor *player.Actor) bool {
	if !actor.Player().Actions().Has[*energy_refill.EnergyRefill](energy_refill.PlayerActionType) {
		return false
	}

	if actor.Player().Progress().Energy() >= actor.Player().Progress().MaxEnergyLimit() {
		return false
	}

	return true
}

func (r *RefillEnergyFull) Do(ctx context.Context, actor *player.Actor, _ actions.Request) (any, error) {
	energyRefillEntry, ok := actor.Player().Actions().Get[*energy_refill.EnergyRefill](energy_refill.PlayerActionType)
	if !ok {
		return nil, errs.ErrNoActiveEnergyRefill
	}

	energyRefillAction := energyRefillEntry.Action()
	progress := actor.Player().Progress()

	refillResult, err := CalculateResult(ctx, actor.Events(), progress, energyRefillAction, model.EffectRunModeApply)
	if err != nil {
		return nil, err
	}

	if progress.Balance() < refillResult.Price() {
		return nil, errs.ErrNotEnoughMoney
	}

	err = progress.BalanceChange(-refillResult.Price())
	if err != nil {
		return nil, err
	}

	_, err = progress.EnergyChange(progress.MaxEnergyLimit())
	if err != nil {
		return nil, err
	}

	return nil, nil
}
