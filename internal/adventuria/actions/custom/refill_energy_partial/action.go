package refill_energy_partial

import (
	"adventuria/internal/adventuria/actions"
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_actions/custom/energy_refill"
	"adventuria/internal/adventuria/player_events/custom/energy_changed"
	"context"
)

type playerEvents interface {
	Save(ctx context.Context, playerEvent *model.PlayerEventInfo) (*model.PlayerEventInfo, error)
}

var _ actions.Action = (*RefillEnergyPartial)(nil)

const Type model.ActionType = "refill_energy_partial"

type RefillEnergyPartial struct {
	actions.ActionBase
	playerEvents playerEvents
}

func NewDef(playerEvents playerEvents) actions.ActionDef {
	return actions.NewAction(
		Type,
		func() actions.Action {
			return &RefillEnergyPartial{
				ActionBase:   actions.NewActionBase(Type),
				playerEvents: playerEvents,
			}
		},
	)
}

func (r *RefillEnergyPartial) CanDo(_ context.Context, actor *player.Actor) bool {
	if !actor.Player().Actions().Has[*energy_refill.EnergyRefill](energy_refill.PlayerActionType) {
		return false
	}

	if actor.Player().Progress().Energy() >= actor.Player().Progress().MaxEnergyLimit() {
		return false
	}

	return true
}

func (r *RefillEnergyPartial) Do(ctx context.Context, actor *player.Actor, _ actions.Request) (any, error) {
	energyRefillEntry, ok := actor.Player().Actions().Get[*energy_refill.EnergyRefill](energy_refill.PlayerActionType)
	if !ok {
		return nil, errs.ErrNoActiveEnergyRefill
	}

	energyRefillAction := energyRefillEntry.Action()

	refillResult, err := CalculateResult(ctx, actor.Events(), energyRefillAction, model.EffectRunModeApply)
	if err != nil {
		return nil, err
	}

	if actor.Player().Progress().Balance() < refillResult.Price() {
		return nil, errs.ErrNotEnoughMoney
	}

	err = actor.Player().Progress().BalanceChange(-refillResult.Price())
	if err != nil {
		return nil, err
	}

	changedAmount, err := actor.Player().Progress().EnergyChange(refillResult.Amount())
	if err != nil {
		return nil, err
	}

	energyChangedEvent, err := energy_changed.NewPlayerEvent(
		model.PlayerEventCreate{
			Player: actor.Player().ID(),
			Season: actor.Player().Progress().Season(),
			Action: actor.Player().Progress().LastAction(),
		},
		energy_changed.Payload{
			Amount: new(changedAmount),
			Source: energy_changed.SourceEnergyRefill,
		},
	)
	if err != nil {
		return nil, err
	}

	_, err = r.playerEvents.Save(ctx, energyChangedEvent)
	if err != nil {
		return nil, err
	}

	return nil, nil
}
