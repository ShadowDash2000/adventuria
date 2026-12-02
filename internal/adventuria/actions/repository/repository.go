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

func (r *Repository) Create(ctx context.Context, action *model.ActionInfo) (*model.ActionInfo, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	collection, err := pb.FindCollectionByNameOrId(schema.CollectionActions)
	if err != nil {
		return nil, err
	}

	record := core.NewRecord(collection)
	err = ActionToRecord(action, record)
	if err != nil {
		return nil, err
	}

	err = pb.Save(record)
	if err != nil {
		return nil, err
	}

	return RecordToAction(record)
}

func (r *Repository) Update(ctx context.Context, action *model.ActionInfo) (*model.ActionInfo, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	record, err := pb.FindRecordById(schema.CollectionActions, action.ID())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrActionNotFound
		}
		return nil, err
	}

	err = ActionToRecord(action, record)
	if err != nil {
		return nil, err
	}

	err = pb.Save(record)
	if err != nil {
		return nil, err
	}

	return RecordToAction(record)
}

func (r *Repository) GetLastPlayerActionBySeasonID(ctx context.Context, playerId, seasonId string) (*model.ActionInfo, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var record core.Record
	err := pb.RecordQuery(schema.CollectionActions).
		Select(pbhelper.DotExpand(schema.CollectionActions, "*")).
		InnerJoin(
			schema.CollectionPlayersProgress,
			dbx.NewExp(pbhelper.Eq(
				pbhelper.DotExpand(schema.CollectionActions, schema.ActionSchema.Id),
				pbhelper.DotExpand(schema.CollectionPlayersProgress, schema.PlayerProgressSchema.LastAction),
			)),
		).
		Where(dbx.HashExp{
			pbhelper.DotExpand(schema.CollectionPlayersProgress, schema.PlayerProgressSchema.Player): playerId,
			pbhelper.DotExpand(schema.CollectionPlayersProgress, schema.PlayerProgressSchema.Season): seasonId,
		}).
		Limit(1).
		One(&record)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrActionNotFound
		}
		return nil, err
	}

	action, err := RecordToAction(&record)
	if err != nil {
		return nil, err
	}

	return action, nil
}

func (r *Repository) GetLastPlayerActionsBySeasonID(ctx context.Context, seasonId string) ([]*model.ActionInfo, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var records []*core.Record
	err := pb.RecordQuery(schema.CollectionActions).
		Select(pbhelper.DotExpand(schema.CollectionActions, "*")).
		InnerJoin(
			schema.CollectionPlayersProgress,
			dbx.NewExp(pbhelper.Eq(
				pbhelper.DotExpand(schema.CollectionActions, schema.ActionSchema.Id),
				pbhelper.DotExpand(schema.CollectionPlayersProgress, schema.PlayerProgressSchema.LastAction),
			)),
		).
		Where(dbx.HashExp{
			pbhelper.DotExpand(schema.CollectionPlayersProgress, schema.PlayerProgressSchema.Season): seasonId,
		}).
		All(&records)
	if err != nil {
		return nil, err
	}

	if len(records) == 0 {
		return nil, nil
	}

	return RecordsToActions(records)
}

func (r *Repository) GetByID(ctx context.Context, id string) (*model.ActionInfo, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	record, err := pb.FindRecordById(schema.CollectionActions, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrActionNotFound
		}
		return nil, err
	}

	return RecordToAction(record)
}
