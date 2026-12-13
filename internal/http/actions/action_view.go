package actions

import (
	"adventuria/internal/adventuria/actions/service/view"
	"adventuria/internal/adventuria/model"
	"encoding/json"
	"time"
)

type actionsResult struct {
	Actions []*actionView `json:"actions"`
	HasMore bool          `json:"has_more"`
	Count   int           `json:"count"`
}

func actionsToResult(res *view.ActionsResult) *actionsResult {
	return &actionsResult{
		Actions: actionsToView(res.Actions),
		HasMore: res.HasMore,
		Count:   res.Count,
	}
}

type actionView struct {
	Id          string             `json:"id"`
	Created     time.Time          `json:"created"`
	Status      model.ActionStatus `json:"status"`
	CellsPassed int                `json:"cells_passed"`
	Player      playerView         `json:"player"`
	Cell        cellView           `json:"cell"`
	Activity    *activityView      `json:"activity,omitempty"`
	Review      *reviewView        `json:"review,omitempty"`
	Events      []*playerEventView `json:"events"`
	UsedItems   []*itemView        `json:"used_items"`
}

func actionToView(action *view.Action) *actionView {
	return &actionView{
		Id:          action.Id,
		Created:     action.Created,
		Status:      action.Status,
		CellsPassed: action.CellsPassed,
		Player:      playerToView(action.Player),
		Cell:        cellToView(action.Cell),
		Activity:    activityToView(action.Activity),
		Review:      reviewToView(action.Review),
		Events:      playerEventsToView(action.Events),
		UsedItems:   itemsToView(action.UsedItems),
	}
}

func actionsToView(actions []*view.Action) []*actionView {
	res := make([]*actionView, len(actions))
	for i, action := range actions {
		res[i] = actionToView(action)
	}
	return res
}

type playerView struct {
	Id     string `json:"id"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
	Color  string `json:"color"`
}

func playerToView(player view.Player) playerView {
	return playerView{
		Id:     player.Id,
		Name:   player.Name,
		Avatar: player.Avatar,
		Color:  player.Color,
	}
}

type cellView struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

func cellToView(cell view.Cell) cellView {
	return cellView{
		Id:   cell.Id,
		Name: cell.Name,
	}
}

type activityView struct {
	Id           string             `json:"id"`
	Type         model.ActivityType `json:"type"`
	Name         string             `json:"name"`
	Slug         string             `json:"slug"`
	Cover        string             `json:"cover"`
	CoverAlt     string             `json:"cover_alt"`
	CampaignTime float64            `json:"campaign_time"`
	IgdbId       string             `json:"igdb_id"`
	SteamId      int                `json:"steam_id"`
	HltbId       int                `json:"hltb_id"`
}

func activityToView(activity *view.Activity) *activityView {
	if activity == nil {
		return nil
	}

	return &activityView{
		Id:           activity.Id,
		Name:         activity.Name,
		Slug:         activity.Slug,
		Cover:        activity.Cover,
		CoverAlt:     activity.CoverAlt,
		CampaignTime: activity.CampaignTime,
		IgdbId:       activity.IgdbId,
		SteamId:      activity.SteamId,
		HltbId:       activity.HltbId,
	}
}

type reviewView struct {
	Comment string  `json:"comment"`
	Score   float64 `json:"score"`
}

func reviewToView(review *view.Review) *reviewView {
	if review == nil {
		return nil
	}

	return &reviewView{
		Comment: review.Comment,
		Score:   review.Score,
	}
}

type playerEventView struct {
	Id      string                `json:"id"`
	Created time.Time             `json:"created"`
	Type    model.PlayerEventType `json:"type"`
	Payload json.RawMessage       `json:"payload"`
}

func playerEventToView(event *view.PlayerEvent) *playerEventView {
	if event == nil {
		return nil
	}

	return &playerEventView{
		Id:      event.Id,
		Created: event.Created,
		Type:    event.Type,
		Payload: event.Payload,
	}
}

func playerEventsToView(events []*view.PlayerEvent) []*playerEventView {
	res := make([]*playerEventView, len(events))
	for i, event := range events {
		res[i] = playerEventToView(event)
	}
	return res
}

type itemView struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

func itemToView(item *view.Item) *itemView {
	if item == nil {
		return nil
	}

	return &itemView{
		Id:          item.Id,
		Name:        item.Name,
		Description: item.Description,
		Icon:        item.Icon,
	}
}

func itemsToView(items []*view.Item) []*itemView {
	res := make([]*itemView, len(items))
	for i := range items {
		res[i] = itemToView(items[i])
	}
	return res
}
