package repository

import (
	"adventuria/internal/adventuria/errs"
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

func (r *Repository) Create(ctx context.Context, hltb *model.HowLongToBeat) (*model.HowLongToBeat, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	collection, err := pb.FindCollectionByNameOrId(schema.CollectionHowLongToBeat)
	if err != nil {
		return nil, err
	}

	record := core.NewRecord(collection)
	HowLongToBeatToRecord(hltb, record)

	err = pb.Save(record)
	if err != nil {
		return nil, err
	}

	return RecordToHowLongToBeat(record), nil
}

func (r *Repository) Update(ctx context.Context, hltb *model.HowLongToBeat) (*model.HowLongToBeat, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	record, err := pb.FindRecordById(schema.CollectionHowLongToBeat, hltb.ID())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrHowLongToBeatNotFound
		}
		return nil, err
	}

	HowLongToBeatToRecord(hltb, record)
	err = pb.Save(record)
	if err != nil {
		return nil, err
	}

	return RecordToHowLongToBeat(record), nil
}

func (r *Repository) ExistsByIdDb(ctx context.Context, idDb int) (bool, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var record struct {
		Id string `db:"id"`
	}
	err := pb.RecordQuery(schema.CollectionHowLongToBeat).
		Select(schema.HowLongToBeatSchema.Id).
		Where(dbx.HashExp{schema.HowLongToBeatSchema.IdDb: idDb}).
		Limit(1).
		One(&record)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (r *Repository) GetByNamePartsAndYear(ctx context.Context, nameParts []string, year int) ([]*model.HowLongToBeat, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var records []*core.Record
	err := pb.RecordQuery(schema.CollectionHowLongToBeat).
		Where(dbx.Like(schema.HowLongToBeatSchema.Name, nameParts...)).
		AndWhere(dbx.Or(
			dbx.HashExp{schema.HowLongToBeatSchema.Year: year},
			dbx.HashExp{schema.HowLongToBeatSchema.Year: 0},
		)).
		All(&records)
	if err != nil {
		return nil, err
	}

	if len(records) == 0 {
		return nil, errs.ErrHowLongToBeatNotFound
	}

	return RecordsToHowLongToBeat(records), nil
}
