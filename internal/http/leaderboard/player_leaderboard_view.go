package leaderboard

import "adventuria/internal/adventuria/player_progress/service/view"

type playerLeaderboardView struct {
	Id             string `json:"id"`
	Name           string `json:"name"`
	Avatar         string `json:"avatar"`
	Color          string `json:"color"`
	IsStreamLive   bool   `json:"is_stream_live"`
	Points         int    `json:"points"`
	GamesCompleted int    `json:"games_completed"`
	Rerolls        int    `json:"rerolls"`
	Drops          int    `json:"drops"`
	CellsPassed    int    `json:"cells_passed"`
	DropsInARow    int    `json:"drops_in_a_row"`
}

func playerLeaderboardToView(player *view.PlayerLeaderboard) *playerLeaderboardView {
	return &playerLeaderboardView{
		Id:             player.Id,
		Name:           player.Name,
		Avatar:         player.Avatar,
		Color:          player.Color,
		IsStreamLive:   player.IsStreamLive,
		Points:         player.Points,
		GamesCompleted: player.GamesCompleted,
		Rerolls:        player.Rerolls,
		Drops:          player.Drops,
		CellsPassed:    player.CellsPassed,
		DropsInARow:    player.DropsInARow,
	}
}

func playersLeaderboardToView(players []*view.PlayerLeaderboard) []*playerLeaderboardView {
	res := make([]*playerLeaderboardView, len(players))
	for i, player := range players {
		res[i] = playerLeaderboardToView(player)
	}
	return res
}
