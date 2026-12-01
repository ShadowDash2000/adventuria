package energy_refill

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/cells"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_actions/custom/energy_refill"
	"context"
)

type playerActions interface {
	Save(ctx context.Context, action *model.PlayerActionInfo) (*model.PlayerActionInfo, error)
}

var _ player.CellReached = (*CellEnergyRefill)(nil)

const Type model.CellType = "energy_refill"

type CellEnergyRefill struct {
	cells.CellBase
	payload       energy_refill.Payload
	playerActions playerActions
}

func NewDef(playerActions playerActions, categories ...string) cells.CellDef {
	return cells.NewCell(
		Type,
		func(cell *model.CellInfo) (cells.Cell, error) {
			return New(playerActions, cell)
		},
		categories...,
	)
}

func New(playerActions playerActions, cell *model.CellInfo) (*CellEnergyRefill, error) {
	payload, err := energy_refill.NewPayloadFromJSON(cell.Payload())
	if err != nil {
		return nil, err
	}

	return &CellEnergyRefill{
		CellBase:      cells.NewCellBase(cell),
		payload:       payload,
		playerActions: playerActions,
	}, nil
}

func (c *CellEnergyRefill) OnPlayerReached(ctx context.Context, actor *player.Actor, _ *cells.ReachedContext) error {
	actor.Player().Progress().SetCanMove(true)

	energyRefillAction, err := energy_refill.New(c.payload)
	if err != nil {
		return err
	}

	action, err := model.NewPlayerAction(model.PlayerActionCreate{
		PlayerId:     actor.Player().ID(),
		ActionId:     actor.Player().LastAction().ActionChainID(),
		PlayerAction: energyRefillAction,
	})
	if err != nil {
		return err
	}

	_, err = c.playerActions.Save(ctx, action)
	if err != nil {
		return err
	}

	return nil
}
