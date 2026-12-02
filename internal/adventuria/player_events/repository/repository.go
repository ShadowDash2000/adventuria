package repository

import (
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbtransaction"
	"context"
	"database/sql"
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type Repository struct {
	pb core.App
}

func NewRepository(pb core.App) *Repository {
	return &Repository{pb: pb}
}

func (r *Repository) Create(ctx context.Context, playerEvent *model.PlayerEventInfo) (*model.PlayerEventInfo, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	collection, err := pb.FindCollectionByNameOrId(schema.CollectionPlayerEvents)
	if err != nil {
		return nil, err
	}

	record := core.NewRecord(collection)
	PlayerEventToRecord(playerEvent, record)

	err = pb.Save(record)
	if err != nil {
		return nil, err
	}

	return RecordToPlayerEvent(record), nil
}

func (r *Repository) Update(ctx context.Context, playerEvent *model.PlayerEventInfo) (*model.PlayerEventInfo, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	record, err := pb.FindRecordById(schema.CollectionPlayerEvents, playerEvent.ID())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrPlayerEventNotFound
		}
		return nil, err
	}

	PlayerEventToRecord(playerEvent, record)
	err = pb.Save(record)
	if err != nil {
		return nil, err
	}

	return RecordToPlayerEvent(record), nil
}
