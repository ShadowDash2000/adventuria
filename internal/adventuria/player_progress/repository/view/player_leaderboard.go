package view

import (
	"adventuria/internal/adventuria/player_progress/service/view"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbhelper"
	"encoding/json"

	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

type playerLeaderboardRow struct {
	Id           string        `db:"id"`
	Name         string        `db:"name"`
	Avatar       string        `db:"avatar"`
	Color        string        `db:"color"`
	IsStreamLive bool          `db:"is_stream_live"`
	Points       int           `db:"points"`
	Rerolls      int           `db:"rerolls"`
	Drops        int           `db:"drops"`
	CellsPassed  int           `db:"cells_passed"`
	DropsInARow  int           `db:"drops_in_a_row"`
	Activities   types.JSONRaw `db:"activities"`
}

type playerLeaderboardActivitiesStats struct {
	GamesCompleted int `json:"games_completed"`
}

func (p *playerLeaderboardRow) toPlayerLeaderboard() (*view.PlayerLeaderboard, error) {
	if p == nil {
		return nil, nil
	}

	var activities *playerLeaderboardActivitiesStats
	err := json.Unmarshal(p.Activities, &activities)
	if err != nil {
		return nil, err
	}

	return &view.PlayerLeaderboard{
		Id:             p.Id,
		Name:           p.Name,
		Avatar:         pbhelper.BuildFilePath(schema.CollectionPlayers, p.Id, p.Avatar),
		Color:          p.Color,
		IsStreamLive:   p.IsStreamLive,
		Points:         p.Points,
		GamesCompleted: activities.GamesCompleted,
		Rerolls:        p.Rerolls,
		Drops:          p.Drops,
		CellsPassed:    p.CellsPassed,
		DropsInARow:    p.DropsInARow,
	}, nil
}
