package repository

import (
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbtransaction"
	"context"
	"database/sql"
	"errors"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

type Repository struct {
	pb core.App
}

func NewRepository(pb core.App) *Repository {
	return &Repository{pb: pb}
}

func (r *Repository) Create(ctx context.Context, season *model.Season) (*model.Season, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	collection, err := pb.FindCollectionByNameOrId(schema.CollectionSeasons)
	if err != nil {
		return nil, err
	}

	record := core.NewRecord(collection)
	err = SeasonToRecord(season, record)
	if err != nil {
		return nil, err
	}

	err = pb.Save(record)
	if err != nil {
		return nil, err
	}

	return RecordToSeason(record), nil
}

func (r *Repository) GetFirst(ctx context.Context) (*model.Season, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var record core.Record
	err := pb.RecordQuery(schema.CollectionSeasons).
		OrderBy("created DESC").
		Limit(1).
		One(&record)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrSeasonNotFound
		}
		return nil, err
	}

	return RecordToSeason(&record), nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*model.Season, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	record, err := pb.FindRecordById(schema.CollectionSeasons, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrSeasonNotFound
		}
		return nil, err
	}

	return RecordToSeason(record), nil
}

func (r *Repository) GetDateEndByID(ctx context.Context, id string) (time.Time, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var dateEnd types.DateTime
	err := pb.RecordQuery(schema.CollectionSeasons).
		Select(schema.SeasonSchema.SeasonDateEnd).
		Where(dbx.HashExp{schema.SeasonSchema.Id: id}).
		Limit(1).
		Row(&dateEnd)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return time.Time{}, errs.ErrSeasonNotFound
		}
		return time.Time{}, err
	}

	return dateEnd.Time(), nil
}
