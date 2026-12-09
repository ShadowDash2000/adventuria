package view

import "context"

type repository interface {
	GetLeaderboard(ctx context.Context, seasonId string, limit int64) ([]*PlayerLeaderboard, error)
}

type PlayerProgress struct {
	repository repository
}

func NewPlayerProgress(repository repository) *PlayerProgress {
	return &PlayerProgress{
		repository: repository,
	}
}

func (p *PlayerProgress) GetLeaderboard(ctx context.Context, seasonId string, limit int64) ([]*PlayerLeaderboard, error) {
	return p.repository.GetLeaderboard(ctx, seasonId, limit)
}
