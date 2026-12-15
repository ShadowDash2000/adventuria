package genresviewrepository

import (
	"adventuria/internal/adventuria/genres/service/view"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbtransaction"
	"context"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type Repository struct {
	pb core.App
}

func NewRepository(app core.App) *Repository {
	return &Repository{pb: app}
}

func (r *Repository) GetAllByName(ctx context.Context, name string) ([]*genresview.Genre, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	q := pb.DB().
		Select(
			schema.GenreSchema.Id,
			schema.GenreSchema.Name,
		).
		From(schema.CollectionGenres)

	if name != "" {
		q.Where(dbx.Like(schema.GenreSchema.Name, name))
	}

	var genreRows []*genreRow
	err := q.All(&genreRows)
	if err != nil {
		return nil, err
	}

	if len(genreRows) == 0 {
		return nil, nil
	}

	res := make([]*genresview.Genre, len(genreRows))
	for i, row := range genreRows {
		res[i] = row.toGenre()
	}

	return res, nil
}
