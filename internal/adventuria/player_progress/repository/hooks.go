package repository

import (
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/schema"
	"context"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type settingsService interface {
	CurrentSeason(ctx context.Context) (string, error)
}

type playerInfoService interface {
	GetByID(ctx context.Context, id string) (*model.PlayerInfo, error)
}

func BindHooks(pb core.App, settings settingsService, playerInfo playerInfoService, notify *Notify) {
	pb.OnRecordAfterCreateSuccess(schema.CollectionPlayersProgress).BindFunc(func(e *core.RecordEvent) error {
		currentSeason, err := settings.CurrentSeason(e.App.Context())
		if err != nil {
			return err
		}

		progress := RecordToPlayerProgress(e.Record)

		playerInfo, err := playerInfo.GetByID(e.App.Context(), progress.Player())
		if err != nil {
			return err
		}

		if progress.Season() == currentSeason {
			notify.NewPlayerNotify(e.App.Context(), playerInfo, progress)
		}

		return e.Next()
	})
}
