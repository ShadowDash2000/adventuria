package genresviewrepository

import "adventuria/internal/adventuria/genres/service/view"

type genreRow struct {
	Id   string `db:"id"`
	Name string `db:"name"`
}

func (g *genreRow) toGenre() *genresview.Genre {
	if g == nil {
		return nil
	}

	return &genresview.Genre{
		Id:   g.Id,
		Name: g.Name,
	}
}
