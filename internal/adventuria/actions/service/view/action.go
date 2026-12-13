package view

import (
	"adventuria/internal/adventuria/model"
	"time"
)

type Action struct {
	Id          string
	Created     time.Time
	Status      model.ActionStatus
	CellsPassed int
	Player      Player
	Cell        Cell
	Activity    *Activity
	Review      *Review
	Events      []*PlayerEvent
	UsedItems   []*Item
}

type Player struct {
	Id     string
	Name   string
	Avatar string
	Color  string
}

type Cell struct {
	Id   string
	Name string
}

type Activity struct {
	Id           string
	Type         model.ActivityType
	Name         string
	Slug         string
	Cover        string
	CoverAlt     string
	CampaignTime float64
	IgdbId       string
	SteamId      int
	HltbId       int
}

type Review struct {
	Comment string
	Score   float64
}

type PlayerEvent struct {
	Id      string
	Created time.Time
	Type    model.PlayerEventType
	Payload []byte
}

type Item struct {
	Id          string
	Name        string
	Description string
	Icon        string
}

type Filter struct {
	ActionPlayerId    *string
	ActionStatuses    []model.ActionStatus
	CellTypes         []model.CellType
	ActionCreatedFrom *time.Time
	ActionCreatedTo   *time.Time
}

type Cursor struct {
	Created time.Time
	Id      string
}
