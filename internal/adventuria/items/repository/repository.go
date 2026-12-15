package itemsrepository

import (
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/items"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/schema"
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

func (r *Repository) GetByID(ctx context.Context, id string) (*model.Item, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	record, err := pb.FindRecordById(schema.CollectionItems, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrItemNotFound
		}
		return nil, err
	}

	return RecordToItem(record), nil
}

func (r *Repository) GetByIDs(ctx context.Context, ids []string) ([]*model.Item, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	records, err := pb.FindRecordsByIds(schema.CollectionItems, ids)
	if err != nil {
		return nil, err
	}

	return RecordsToItems(records), nil
}

func (r *Repository) GetByFilter(ctx context.Context, filter items.Filter) ([]*model.Item, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var records []*core.Record
	q := pb.RecordQuery(schema.CollectionItems)
	buildQueryFromFilter(filter, q)
	err := q.All(&records)
	if err != nil {
		return nil, err
	}

	return RecordsToItems(records), nil
}

func (r *Repository) GetIDsByFilter(ctx context.Context, filter items.Filter) ([]string, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var ids []string
	q := pb.DB().
		Select(schema.ItemSchema.Id).
		From(schema.CollectionItems)
	buildQueryFromFilter(filter, q)
	err := q.Column(&ids)
	if err != nil {
		return nil, err
	}

	return ids, nil
}

func (r *Repository) GetByName(ctx context.Context, name string) (*model.Item, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var record core.Record
	err := pb.RecordQuery(schema.CollectionItems).
		Where(dbx.HashExp{schema.ItemSchema.Name: name}).
		Limit(1).
		One(&record)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrItemNotFound
		}
		return nil, err
	}

	return RecordToItem(&record), nil
}

func (r *Repository) GetBySlug(ctx context.Context, slug string) (*model.Item, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var record core.Record
	err := pb.RecordQuery(schema.CollectionItems).
		Where(dbx.HashExp{schema.ItemSchema.Slug: slug}).
		Limit(1).
		One(&record)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrItemNotFound
		}
		return nil, err
	}

	return RecordToItem(&record), nil
}
