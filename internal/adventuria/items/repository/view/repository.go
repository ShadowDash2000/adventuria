package itemsviewrepository

import (
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/items/service/view"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbhelper"
	"adventuria/pkg/pbtransaction"
	"context"
	"database/sql"
	"errors"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type Repository struct {
	pb core.App
}

func NewRepository(pb core.App) *Repository {
	return &Repository{pb: pb}
}

func baseQuery(pb core.App) *dbx.SelectQuery {
	return pb.DB().
		Select(
			schema.ItemSchema.Id,
			schema.ItemSchema.Type,
			schema.ItemSchema.Name,
			schema.ItemSchema.Description,
			schema.ItemSchema.Icon,
			schema.ItemSchema.Price,
		).
		From(schema.CollectionItems)
}

func (r *Repository) GetByID(ctx context.Context, id string) (*itemsview.Item, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var item itemRow
	err := baseQuery(pb).
		Where(dbx.HashExp{
			schema.ItemSchema.Id: id,
		}).
		One(&item)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrItemNotFound
		}
		return nil, err
	}

	return item.toItem(), nil
}

func (r *Repository) GetByIDs(ctx context.Context, ids []string) ([]*itemsview.Item, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var itemRows []*itemRow
	err := baseQuery(pb).
		Where(dbx.In(
			schema.ItemSchema.Id,
			pbhelper.SliceToAny(ids)...,
		)).
		All(&itemRows)
	if err != nil {
		return nil, err
	}

	if len(itemRows) == 0 {
		return nil, nil
	}

	res := make([]*itemsview.Item, len(itemRows))
	for i, row := range itemRows {
		res[i] = row.toItem()
	}

	return res, nil
}

func (r *Repository) GetByFilter(ctx context.Context, filter itemsview.Filter) ([]*itemsview.Item, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	q := baseQuery(pb)
	buildQueryFromFilter(filter, q)

	var itemRows []*itemRow
	err := q.All(&itemRows)
	if err != nil {
		return nil, err
	}

	if len(itemRows) == 0 {
		return nil, nil
	}

	res := make([]*itemsview.Item, len(itemRows))
	for i, row := range itemRows {
		res[i] = row.toItem()
	}

	return res, nil
}
