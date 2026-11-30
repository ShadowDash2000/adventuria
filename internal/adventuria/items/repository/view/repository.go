package view

import (
	itemView "adventuria/internal/adventuria/items/service/view"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbhelper"
	"adventuria/pkg/pbtransaction"
	"context"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type Repository struct {
	pb core.App
}

func NewRepository(pb core.App) *Repository {
	return &Repository{pb: pb}
}

func (r *Repository) GetByIDs(ctx context.Context, ids []string) ([]*itemView.Item, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb)

	var itemRows []*itemRow
	err := pb.DB().
		Select(
			schema.ItemSchema.Id,
			schema.ItemSchema.Name,
			schema.ItemSchema.Description,
			schema.ItemSchema.Icon,
			schema.ItemSchema.Price,
		).
		From(schema.CollectionItems).
		Where(dbx.In(
			schema.ItemSchema.Id,
			pbhelper.SliceToAny(ids)...,
		)).
		WithContext(ctx).
		All(&itemRows)
	if err != nil {
		return nil, err
	}

	if len(itemRows) == 0 {
		return nil, nil
	}

	res := make([]*itemView.Item, len(itemRows))
	for i, row := range itemRows {
		res[i] = row.toItem()
	}

	return res, nil
}
