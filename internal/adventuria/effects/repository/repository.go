package repository

import (
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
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

func (r *Repository) GetByID(ctx context.Context, id string) (*model.EffectInfo, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	record, err := pb.FindRecordById(schema.CollectionEffects, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrEffectNotFound
		}
		return nil, err
	}

	return RecordToEffect(record), nil
}

func (r *Repository) GetByIDs(ctx context.Context, ids []string) ([]*model.EffectInfo, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	records, err := pb.FindRecordsByIds(schema.CollectionEffects, ids)
	if err != nil {
		return nil, err
	}

	return RecordsToEffects(records), nil
}

func (r *Repository) GetAllByItemID(ctx context.Context, itemId string) ([]*model.EffectInfo, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var itemRecord core.Record
	err := pb.RecordQuery(schema.CollectionItems).
		Where(dbx.HashExp{schema.ItemSchema.Id: itemId}).
		Limit(1).
		One(&itemRecord)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrItemNotFound
		}
		return nil, err
	}

	var records []*core.Record
	err = pb.RecordQuery(schema.CollectionEffects).
		Where(dbx.In(
			schema.EffectSchema.Id,
			pbhelper.SliceToAny(
				itemRecord.GetStringSlice(schema.ItemSchema.Effects))...,
		)).
		All(&records)
	if err != nil {
		return nil, err
	}

	return RecordsToEffects(records), nil
}
