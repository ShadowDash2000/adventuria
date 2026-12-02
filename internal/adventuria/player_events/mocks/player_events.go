package mocks

import (
	"adventuria/internal/adventuria/model"
	"context"
)

type PlayerEvents struct {
	SaveFunc func(ctx context.Context, playerEvent *model.PlayerEventInfo) (*model.PlayerEventInfo, error)
}

func (m *PlayerEvents) Save(ctx context.Context, playerEvent *model.PlayerEventInfo) (*model.PlayerEventInfo, error) {
	if m.SaveFunc != nil {
		return m.SaveFunc(ctx, playerEvent)
	}

	return nil, nil
}
