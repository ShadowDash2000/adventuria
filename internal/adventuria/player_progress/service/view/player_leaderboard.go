package view

type PlayerLeaderboard struct {
	Id             string
	Name           string
	Avatar         string
	Color          string
	IsStreamLive   bool
	Points         int
	GamesCompleted int
	Rerolls        int
	Drops          int
	CellsPassed    int
	DropsInARow    int
}
