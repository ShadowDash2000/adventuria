package player

import (
	"adventuria/internal/adventuria/board/actors"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/cells"
	"adventuria/internal/adventuria/model"
	"context"
)

type actionsService interface {
	Save(ctx context.Context, action *model.ActionInfo) (*model.ActionInfo, error)
}

type notifyService interface {
	ActorMovedNotify(ctx context.Context, actorRef actors.ActorRef, moves []*model.MoveResult)
}

var _ actors.Actor = (*Actor)(nil)

type Actor struct {
	actions actionsService
	notify  notifyService
	player  *model.Player
	events  *events.Events
}

func NewPlayerActor(actions actionsService, notify notifyService, events *events.Events, player *model.Player) *Actor {
	return &Actor{
		actions: actions,
		notify:  notify,
		player:  player,
		events:  events,
	}
}

func (a *Actor) Player() *model.Player {
	return a.player
}

func (a *Actor) Events() *events.Events {
	return a.events
}

func (a *Actor) Ref() actors.ActorRef {
	return actors.ActorRef{
		Id:   a.player.ID(),
		Kind: actors.ActorKindPlayer,
	}
}

func (a *Actor) Position() model.ActorPosition {
	return model.ActorPosition{
		WorldId:        a.player.Progress().CurrentWorld(),
		CellId:         a.player.LastAction().Cell(),
		CellLocalOrder: a.player.Progress().CellsPassed(),
	}
}

func (a *Actor) ChangeWorld(ctx context.Context, worldID string) error {
	progress := a.player.Progress()
	oldWorldID := progress.CurrentWorld()

	progress.SetCurrentWorld(worldID)
	progress.SetCellsPassed(0)

	return a.events.OnWorldChanged().Trigger(ctx, &events.OnWorldChangedEvent{
		OldWorldId: oldWorldID,
		NewWorldId: worldID,
	})
}

func (a *Actor) ApplyMovement(ctx context.Context, movement model.ActorMovement) error {
	progress := a.player.Progress()
	progress.SetCellsPassed(movement.Position.CellLocalOrder)

	newAction, err := model.NewAction(model.ActionCreate{
		Player: a.player.ID(),
		Cell:   movement.Position.CellId,
		Status: model.ActionStatusMove,
	})
	if err != nil {
		return err
	}

	newAction.SetCellsPassed(movement.Steps)

	newAction, err = a.actions.Save(ctx, newAction)
	if err != nil {
		return err
	}

	a.player.SetLastAction(newAction)
	progress.SetCanMove(false)

	return a.events.OnAfterApplyMovement().Trigger(ctx, &events.OnAfterApplyMovementEvent{
		Steps: movement.Steps,
	})
}

func (a *Actor) LeaveCell(ctx context.Context, cell cells.Cell) error {
	if reaction, ok := cell.(CellLeft); ok {
		return reaction.OnPlayerLeft(ctx, a)
	}

	if reaction, ok := cell.(actors.ActorCellLeft); ok {
		return reaction.OnActorLeft(ctx, a)
	}

	return nil
}

func (a *Actor) ReachCell(ctx context.Context, cell cells.Cell, reached *cells.ReachedContext) error {
	if reaction, ok := cell.(CellReached); ok {
		return reaction.OnPlayerReached(ctx, a, reached)
	}

	if reaction, ok := cell.(actors.ActorCellReached); ok {
		return reaction.OnActorReached(ctx, a, reached)
	}

	return nil
}

func (a *Actor) AfterMovement(ctx context.Context, movement model.ActorMovement) error {
	if movement.Steps > 0 && movement.Laps > 0 {
		return a.events.OnNewLap().Trigger(ctx, &events.OnNewLapEvent{
			Laps: movement.Laps,
		})
	}

	return nil
}

func (a *Actor) MovementFinished(ctx context.Context, moves []*model.MoveResult) error {
	err := a.events.OnMovementFinished().Trigger(ctx, &events.OnMovementFinishedEvent{
		Position: a.Position(),
	})
	if err != nil {
		return err
	}

	a.notify.ActorMovedNotify(ctx, a.Ref(), moves)

	return nil
}
