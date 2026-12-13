package view

import (
	"adventuria/internal/adventuria/actions/service/view"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbhelper"

	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

type actionRow struct {
	Id          string             `db:"id"`
	Created     types.DateTime     `db:"created"`
	Status      model.ActionStatus `db:"status"`
	CellsPassed int                `db:"cells_passed"`
	State       types.JSONRaw      `db:"state"`

	PlayerId     string `db:"player_id"`
	PlayerName   string `db:"player_name"`
	PlayerAvatar string `db:"player_avatar"`
	PlayerColor  string `db:"player_color"`

	CellId   string `db:"cell_id"`
	CellName string `db:"cell_name"`

	ActivityId           *string             `db:"activity_id"`
	ActivityType         *model.ActivityType `db:"activity_type"`
	ActivityName         *string             `db:"activity_name"`
	ActivitySlug         *string             `db:"activity_slug"`
	ActivityCover        *string             `db:"activity_cover"`
	ActivityCoverAlt     *string             `db:"activity_cover_alt"`
	ActivityCampaignTime *float64            `db:"activity_campaign_time"`
	ActivityIgdbId       *string             `db:"activity_igdb_id"`
	ActivitySteamId      *int                `db:"activity_steam_id"`
	ActivityHltbId       *int                `db:"activity_hltb_id"`

	ReviewId      *string  `db:"review_id"`
	ReviewComment *string  `db:"review_comment"`
	ReviewScore   *float64 `db:"review_score"`
}

func (a *actionRow) toAction(playerEvents []*view.PlayerEvent, usedItems []*view.Item) *view.Action {
	if a == nil {
		return nil
	}

	var activity *view.Activity
	if a.ActivityId != nil {
		activity = &view.Activity{
			Id:           *a.ActivityId,
			Type:         *a.ActivityType,
			Name:         *a.ActivityName,
			Slug:         *a.ActivitySlug,
			Cover:        *a.ActivityCover,
			CoverAlt:     pbhelper.BuildFilePath(schema.CollectionActivities, *a.ActivityId, *a.ActivityCoverAlt),
			CampaignTime: *a.ActivityCampaignTime,
			IgdbId:       *a.ActivityIgdbId,
			SteamId:      *a.ActivitySteamId,
			HltbId:       *a.ActivityHltbId,
		}
	}

	var review *view.Review
	if a.ReviewId != nil {
		review = &view.Review{
			Score:   *a.ReviewScore,
			Comment: *a.ReviewComment,
		}
	}

	return &view.Action{
		Id:          a.Id,
		Created:     a.Created.Time(),
		Status:      a.Status,
		CellsPassed: a.CellsPassed,
		Player: view.Player{
			Id:     a.PlayerId,
			Name:   a.PlayerName,
			Avatar: pbhelper.BuildFilePath(schema.CollectionPlayers, a.PlayerId, a.PlayerAvatar),
			Color:  a.PlayerColor,
		},
		Cell: view.Cell{
			Id:   a.CellId,
			Name: a.CellName,
		},
		Activity:  activity,
		Review:    review,
		Events:    playerEvents,
		UsedItems: usedItems,
	}
}

type actionState struct {
	UsedItems []struct {
		Id string `json:"id"`
	} `json:"used_items"`
}

type playerEventRow struct {
	Id      string                `db:"id"`
	Created types.DateTime        `db:"created"`
	Type    model.PlayerEventType `db:"type"`
	Action  string                `db:"action"`
	Payload types.JSONRaw         `db:"payload"`
}

func (p *playerEventRow) toPlayerEvent() *view.PlayerEvent {
	if p == nil {
		return nil
	}

	return &view.PlayerEvent{
		Id:      p.Id,
		Created: p.Created.Time(),
		Type:    p.Type,
		Payload: p.Payload,
	}
}

type itemRow struct {
	Id          string `db:"id"`
	Name        string `db:"name"`
	Description string `db:"description"`
	Icon        string `db:"icon"`
}

func (i *itemRow) toItem() *view.Item {
	if i == nil {
		return nil
	}

	return &view.Item{
		Id:          i.Id,
		Name:        i.Name,
		Description: i.Description,
		Icon:        pbhelper.BuildFilePath(schema.CollectionItems, i.Id, i.Icon),
	}
}
