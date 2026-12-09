package view

import (
	"adventuria/internal/adventuria/player_progress/service/view"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbhelper"
	"adventuria/pkg/pbtransaction"
	"context"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type Repository struct {
	pb core.App
}

func NewRepository(pb core.App) *Repository {
	return &Repository{pb: pb}
}

func (r *Repository) GetLeaderboard(ctx context.Context, seasonId string, limit int64) ([]*view.PlayerLeaderboard, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	playerProgressTable := schema.CollectionPlayersProgress
	playersTable := schema.CollectionPlayers
	playerStatsTable := schema.CollectionPlayerStats

	playerProgressPlayer := pbhelper.DotExpand(playerProgressTable, schema.PlayerProgressSchema.Player)
	playerProgressSeason := pbhelper.DotExpand(playerProgressTable, schema.PlayerProgressSchema.Season)
	playerProgressPoints := pbhelper.DotExpand(playerProgressTable, schema.PlayerProgressSchema.Points)
	playerProgressDropsInARow := pbhelper.DotExpand(playerProgressTable, schema.PlayerProgressSchema.DropsInARow)

	playerId := pbhelper.DotExpand(playersTable, schema.PlayerSchema.Id)
	playerName := pbhelper.DotExpand(playersTable, schema.PlayerSchema.Name)
	playerAvatar := pbhelper.DotExpand(playersTable, schema.PlayerSchema.Avatar)
	playerColor := pbhelper.DotExpand(playersTable, schema.PlayerSchema.Color)
	playerIsStreamLive := pbhelper.DotExpand(playersTable, schema.PlayerSchema.IsStreamLive)

	playerStatsPlayer := pbhelper.DotExpand(playerStatsTable, schema.PlayerStatsSchema.Player)
	playerStatsSeason := pbhelper.DotExpand(playerStatsTable, schema.PlayerStatsSchema.Season)
	playerStatsRerolls := pbhelper.DotExpand(playerStatsTable, schema.PlayerStatsSchema.Rerolls)
	playerStatsDrops := pbhelper.DotExpand(playerStatsTable, schema.PlayerStatsSchema.Drops)
	playerStatsCellsPassed := pbhelper.DotExpand(playerStatsTable, schema.PlayerStatsSchema.CellsPassed)
	playerStatsActivities := pbhelper.DotExpand(playerStatsTable, schema.PlayerStatsSchema.Activities)

	var playerRows []*playerLeaderboardRow
	err := pb.DB().
		Select(
			playerId,
			playerName,
			playerAvatar,
			playerColor,
			playerIsStreamLive,
			playerProgressPoints,
			playerStatsRerolls,
			playerStatsDrops,
			playerStatsCellsPassed,
			playerProgressDropsInARow,
			playerStatsActivities,
		).
		From(playerProgressTable).
		InnerJoin(
			playersTable,
			dbx.NewExp(pbhelper.Eq(playerProgressPlayer, playerId)),
		).
		InnerJoin(
			playerStatsTable,
			dbx.And(
				dbx.NewExp(pbhelper.Eq(playerProgressPlayer, playerStatsPlayer)),
				dbx.NewExp(pbhelper.Eq(playerProgressSeason, playerStatsSeason)),
			),
		).
		Where(dbx.HashExp{
			playerProgressSeason: seasonId,
		}).
		OrderBy(playerProgressPoints + " DESC").
		Limit(limit).
		All(&playerRows)
	if err != nil {
		return nil, err
	}

	if len(playerRows) == 0 {
		return nil, nil
	}

	res := make([]*view.PlayerLeaderboard, len(playerRows))
	for i, row := range playerRows {
		res[i], err = row.toPlayerLeaderboard()
		if err != nil {
			return nil, err
		}
	}

	return res, nil
}
