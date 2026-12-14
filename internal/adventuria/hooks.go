package adventuria

import (
	"adventuria/internal/adventuria/npcs"
	"adventuria/internal/adventuria/player_events/custom/energy_changed"
	"adventuria/internal/adventuria/schema"
	"adventuria/internal/adventuria/settings"
	"adventuria/pkg/pbhelper"
	"adventuria/pkg/pbrealtime"
	"context"
	"database/sql"
	"errors"
	"path"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func (g *Game) bindHooks(ctxGlobal context.Context, pb core.App) {
	pb.OnRecordUpdate(schema.CollectionSettings).BindFunc(func(e *core.RecordEvent) error {
		if ok := e.Record.GetBool(schema.SettingsSchema.KillParser); ok {
			err := g.onKillParser().Trigger(e.App.Context(), &onKillParserEvent{})
			if err != nil {
				e.App.Logger().Error("Failed to trigger kill parser event", "err", err)
			}
			e.Record.Set(schema.SettingsSchema.KillParser, false)
		}
		return e.Next()
	})

	pb.OnRecordAfterDeleteSuccess(schema.CollectionActions).BindFunc(func(e *core.RecordEvent) error {
		reviewId := e.Record.GetString(schema.ActionSchema.Review)
		if reviewId == "" {
			return e.Next()
		}

		var record core.Record
		err := e.App.RecordQuery(schema.CollectionReviews).
			Where(dbx.HashExp{
				schema.ReviewSchema.Id: reviewId,
			}).
			Limit(1).
			One(&record)
		if err != nil {
			return err
		}

		err = e.App.Delete(&record)
		if err != nil {
			return err
		}

		return e.Next()
	})

	pb.OnRecordDeleteExecute(schema.CollectionActions).BindFunc(func(e *core.RecordEvent) error {
		initialApp := e.App

		err := e.App.RunInTransaction(func(txApp core.App) error {
			var playerEventRecords []*core.Record
			err := txApp.RecordQuery(schema.CollectionPlayerEvents).
				Where(dbx.HashExp{
					schema.PlayerEventsSchema.Action: e.Record.Id,
				}).
				All(&playerEventRecords)
			if err != nil {
				return err
			}

			for _, record := range playerEventRecords {
				err = txApp.Delete(record)
				if err != nil {
					return err
				}
			}

			var playerActionRecords []*core.Record
			err = txApp.RecordQuery(schema.CollectionPlayerActions).
				Where(dbx.HashExp{
					schema.PlayerActionsSchema.Action: e.Record.Id,
				}).
				All(&playerActionRecords)
			if err != nil {
				return err
			}

			for _, record := range playerActionRecords {
				err = txApp.Delete(record)
				if err != nil {
					return err
				}
			}

			e.App = txApp
			return e.Next()
		})

		e.App = initialApp

		return err
	})

	pb.OnRecordAfterDeleteSuccess(schema.CollectionReviews).BindFunc(func(e *core.RecordEvent) error {
		filesIds := e.Record.GetStringSlice(schema.ReviewSchema.Files)
		if len(filesIds) == 0 {
			return e.Next()
		}

		var records []*core.Record
		err := e.App.RecordQuery(schema.CollectionReviewsFiles).
			Where(dbx.In(
				schema.ReviewsFilesSchema.Id,
				pbhelper.SliceToAny(filesIds)...,
			)).
			All(&records)
		if err != nil {
			return err
		}

		for _, record := range records {
			err = e.App.Delete(record)
			if err != nil {
				return err
			}
		}

		return e.Next()
	})

	pb.OnRecordAfterDeleteSuccess(schema.CollectionPlayersProgress).BindFunc(func(e *core.RecordEvent) error {
		playerId := e.Record.GetString(schema.PlayerProgressSchema.Player)
		seasonId := e.Record.GetString(schema.PlayerProgressSchema.Season)

		var record core.Record
		err := e.App.RecordQuery(schema.CollectionPlayerStats).
			Where(dbx.HashExp{
				schema.PlayerStatsSchema.Player: playerId,
				schema.PlayerStatsSchema.Season: seasonId,
			}).
			Limit(1).
			One(&record)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return e.Next()
			}
			return err
		}

		err = e.App.Delete(&record)
		if err != nil {
			return err
		}

		return e.Next()
	})

	pb.OnFileDownloadRequest().BindFunc(func(e *core.FileDownloadRequestEvent) error {
		if !e.Request.URL.Query().Has("webp") {
			return e.Next()
		}

		if e.Record.Collection().Name != schema.CollectionCells || e.FileField.Name != schema.CellSchema.Icon {
			return e.Next()
		}

		webpPath, err := g.webp.GetOrCreate(e.Request.Context(), e.ServedPath)
		if err != nil {
			return err
		}

		e.ServedPath = webpPath
		e.ServedName = path.Base(webpPath)

		return e.Next()
	})

	g.npc.OnUpdateStart().BindFunc(func(_ context.Context, e *npcs.UpdateStartEvent) error {
		err := pbrealtime.Notify(ctxGlobal, pb, "cell_events_scheduler_start", nil)
		if err != nil {
			pb.Logger().Error("Failed to notify cell events scheduler start", "error", err)
		}

		return e.Next()
	})

	g.npc.OnUpdateEnd().BindFunc(func(_ context.Context, e *npcs.UpdateEndEvent) error {
		err := pbrealtime.Notify(ctxGlobal, pb, "cell_events_scheduler_end", nil)
		if err != nil {
			pb.Logger().Error("Failed to notify cell events scheduler end", "error", err)
		}

		return e.Next()
	})

	g.settings.OnNewDay().BindFunc(func(ctx context.Context, e *settings.OnNewDayEvent) error {
		progresses, err := g.playerProgress.GetAllBySeasonID(ctx, e.Season.ID())
		if err != nil {
			return err
		}

		energyAmount := e.Settings.EnergyPerDay() * e.DaysPassed
		for _, p := range progresses {
			_, err = g.playerProgress.ChangeEnergyOutbox(ctx, p.Player(), p.ID(), energyAmount, energy_changed.SourceDailyReward)
			if err != nil {
				return err
			}
		}

		return e.Next()
	})
}
