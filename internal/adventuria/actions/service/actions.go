package service

import (
	"adventuria/internal/adventuria/actions"
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"context"
	"errors"
)

type repository interface {
	Create(ctx context.Context, action *model.ActionInfo) (*model.ActionInfo, error)
	Update(ctx context.Context, action *model.ActionInfo) (*model.ActionInfo, error)
	GetLastPlayerActionBySeasonID(ctx context.Context, playerId, seasonId string) (*model.ActionInfo, error)
	GetLastPlayerActionsBySeasonID(ctx context.Context, seasonId string) ([]*model.ActionInfo, error)
	GetByID(ctx context.Context, id string) (*model.ActionInfo, error)
}

type worlds interface {
	GetDefault(ctx context.Context) (*model.World, error)
}

type cells interface {
	GetByLocalOrder(ctx context.Context, worldId string, order int) (*model.CellInfo, error)
}

type Actions struct {
	repository repository
	worlds     worlds
	cells      cells
}

func NewActions(repository repository, worlds worlds, cells cells) *Actions {
	return &Actions{
		repository: repository,
		worlds:     worlds,
		cells:      cells,
	}
}

func (a *Actions) Save(ctx context.Context, action *model.ActionInfo) (*model.ActionInfo, error) {
	if action.IsNew() {
		return a.repository.Create(ctx, action)
	}

	return a.repository.Update(ctx, action)
}

func (a *Actions) GetLastOrDefault(ctx context.Context, playerId, seasonId string) (*model.ActionInfo, error) {
	action, err := a.repository.GetLastPlayerActionBySeasonID(ctx, playerId, seasonId)
	if err == nil {
		return action, nil
	} else if !errors.Is(err, errs.ErrActionNotFound) {
		return nil, err
	}

	world, err := a.worlds.GetDefault(ctx)
	if err != nil {
		return nil, err
	}

	cell, err := a.cells.GetByLocalOrder(ctx, world.ID(), 0)
	if err != nil {
		return nil, err
	}

	action, err = model.NewAction(model.ActionCreate{
		Player: playerId,
		Cell:   cell.ID(),
		Status: model.ActionStatusNone,
	})

	return action, nil
}

func (a *Actions) GetLast(ctx context.Context, playerId, seasonId string) (*model.ActionInfo, error) {
	return a.repository.GetLastPlayerActionBySeasonID(ctx, playerId, seasonId)
}

func (a *Actions) GetAllLast(ctx context.Context, seasonId string) ([]*model.ActionInfo, error) {
	return a.repository.GetLastPlayerActionsBySeasonID(ctx, seasonId)
}

func (a *Actions) canDoAction(ctx context.Context, actor *player.Actor, actionDef actions.ActionDef) bool {
	action := actionDef.New()

	return action.CanDo(ctx, actor)
}

func (a *Actions) CanDo(ctx context.Context, actor *player.Actor, t model.ActionType) bool {
	actionDef, ok := actions.Get(t)
	if !ok {
		return false
	}

	return a.canDoAction(ctx, actor, actionDef)
}

func (a *Actions) Do(ctx context.Context, actor *player.Actor, req actions.Request, t model.ActionType) (any, error) {
	if actionDef, ok := actions.Get(t); ok {
		return actionDef.New().Do(ctx, actor, req)
	}
	return nil, errs.ErrUnknownAction
}

func (a *Actions) AvailableActions(ctx context.Context, actor *player.Actor) []model.ActionType {
	var res []model.ActionType
	for _, actionDef := range actions.GetAll() {
		if a.canDoAction(ctx, actor, actionDef) {
			res = append(res, actionDef.Type())
		}
	}

	return res
}

func (a *Actions) HasActionsInCategory(ctx context.Context, actor *player.Actor, category string) bool {
	for _, actionDef := range actions.GetAll() {
		action := actionDef.New()

		if !action.InCategory(category) {
			continue
		}

		if a.canDoAction(ctx, actor, actionDef) {
			return true
		}
	}

	return false
}

func (a *Actions) HasActionsInCategories(ctx context.Context, actor *player.Actor, categories []string) bool {
	for _, actionDef := range actions.GetAll() {
		action := actionDef.New()

		if !action.InCategories(categories) {
			continue
		}

		if a.canDoAction(ctx, actor, actionDef) {
			return true
		}
	}

	return false
}

func (a *Actions) GetView(ctx context.Context, actor *player.Actor, t model.ActionType) (any, error) {
	if actionDef, ok := actions.Get(t); ok {
		action := actionDef.New()
		if actionWithView, ok := action.(actions.View); ok {
			return actionWithView.GetView(ctx, actor)
		}
	}
	return nil, errs.ErrUnknownAction
}

func (a *Actions) GetByID(ctx context.Context, id string) (*model.ActionInfo, error) {
	return a.repository.GetByID(ctx, id)
}
