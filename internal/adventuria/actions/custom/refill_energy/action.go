package refill_energy

import (
	"adventuria/internal/adventuria/actions"
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_actions/custom/energy_refill"
	"context"
)

var _ actions.Action = (*RefillEnergy)(nil)

const Type model.ActionType = "refill_energy"

type RefillEnergy struct {
	actions.ActionBase
}

func NewDef() actions.ActionDef {
	return actions.NewAction(
		Type,
		func() actions.Action {
			return &RefillEnergy{
				ActionBase: actions.NewActionBase(Type),
			}
		},
	)
}

func (r *RefillEnergy) CanDo(_ context.Context, actor *player.Actor) bool {
	return actor.Player().Actions().Has[*energy_refill.EnergyRefill](energy_refill.PlayerActionType)
}

func (r *RefillEnergy) Do(_ context.Context, _ *player.Actor, _ actions.Request) (any, error) {
	return nil, errs.ErrDontDoThat
}
