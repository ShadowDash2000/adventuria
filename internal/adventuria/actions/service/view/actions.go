package view

import "context"

type repository interface {
	Count(ctx context.Context, filter Filter) (int, error)
	GetActions(ctx context.Context, filter Filter, cursor *Cursor, limit int64, playerEventsLimit int) ([]*Action, bool, error)
}

type Actions struct {
	repository repository
}

func NewActions(repository repository) *Actions {
	return &Actions{
		repository: repository,
	}
}

type ActionsResult struct {
	Actions []*Action
	HasMore bool
	Count   int
}

func (a *Actions) GetActions(ctx context.Context, filter Filter, cursor *Cursor, limit int64) (*ActionsResult, error) {
	count, err := a.repository.Count(ctx, filter)
	if err != nil {
		return nil, err
	}

	res := &ActionsResult{
		Count: count,
	}

	if count == 0 {
		return res, nil
	}

	actions, hasMore, err := a.repository.GetActions(ctx, filter, cursor, limit, 20)
	if err != nil {
		return nil, err
	}

	res.Actions = actions
	res.HasMore = hasMore

	return res, nil
}
