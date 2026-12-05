package player_progress

import "context"

type repositoryNotify interface {
	BalanceChangeNotify(ctx context.Context, id string, amount int)
	EnergyChangeNotify(ctx context.Context, id string, amount int)
	ItemWheelsChangeNotify(ctx context.Context, id string, amount int)
}

type PlayerProgressNotify struct {
	repository repositoryNotify
}

func NewPlayerProgressNotify(repository repositoryNotify) *PlayerProgressNotify {
	return &PlayerProgressNotify{
		repository: repository,
	}
}

func (p *PlayerProgressNotify) BalanceChangeNotify(ctx context.Context, id string, amount int) {
	p.repository.BalanceChangeNotify(ctx, id, amount)
}

func (p *PlayerProgressNotify) EnergyChangeNotify(ctx context.Context, id string, amount int) {
	p.repository.EnergyChangeNotify(ctx, id, amount)
}

func (p *PlayerProgressNotify) ItemWheelsChangeNotify(ctx context.Context, id string, amount int) {
	p.repository.ItemWheelsChangeNotify(ctx, id, amount)
}
