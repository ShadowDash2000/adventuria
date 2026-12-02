package repository

import (
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbtransaction"
	"context"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type Repository struct {
	pb core.App
}

func NewRepository(pb core.App) *Repository {
	return &Repository{pb: pb}
}

func (r *Repository) GetByIDs(ctx context.Context, ids []string) ([]*model.ActionEventInfo, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	records, err := pb.FindRecordsByIds(schema.CollectionActionEvents, ids)
	if err != nil {
		return nil, err
	}

	return RecordsToActionEvents(records), nil
}
