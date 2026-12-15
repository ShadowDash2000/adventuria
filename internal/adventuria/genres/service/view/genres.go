package genresview

import "context"

type repository interface {
	GetAllByName(ctx context.Context, name string) ([]*Genre, error)
}

type Genres struct {
	repository repository
}

func NewGenres(repository repository) *Genres {
	return &Genres{
		repository: repository,
	}
}

func (g *Genres) GetAllByName(ctx context.Context, name string) ([]*Genre, error) {
	return g.repository.GetAllByName(ctx, name)
}
