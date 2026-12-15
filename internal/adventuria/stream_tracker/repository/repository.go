package repository

import (
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbrealtime"
	"adventuria/pkg/pbtransaction"
	"context"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type Repository struct {
	pb core.App
}

func NewRepository(pb core.App) *Repository {
	return &Repository{pb: pb}
}

func (r *Repository) UpdateStreamStatusOrSkip(ctx context.Context, playerId string, status bool) (bool, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	res, err := pb.DB().
		Update(
			schema.CollectionPlayers,
			dbx.Params{
				schema.PlayerSchema.IsStreamLive: status,
			},
			dbx.HashExp{
				schema.PlayerSchema.Id:           playerId,
				schema.PlayerSchema.IsStreamLive: !status,
			},
		).
		Execute()
	if err != nil {
		return false, err
	}

	rowsAffected, _ := res.RowsAffected()

	return rowsAffected > 0, nil
}

func (r *Repository) StreamStatusChangeNotify(ctx context.Context, playerId string, status bool) {
	pbtransaction.AfterCommit(ctx, r.pb, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
		defer cancel()

		_ = pbrealtime.Notify(ctx, r.pb, "stream_status_change", struct {
			PlayerId string `json:"player_id"`
			Status   bool   `json:"status"`
		}{
			PlayerId: playerId,
			Status:   status,
		})
	})
}
