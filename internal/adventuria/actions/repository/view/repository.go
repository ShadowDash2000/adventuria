package view

import (
	"adventuria/internal/adventuria/actions/service/view"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbhelper"
	"adventuria/pkg/pbtransaction"
	"context"
	"encoding/json"
	"errors"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type Repository struct {
	pb core.App
}

func NewRepository(pb core.App) *Repository {
	return &Repository{pb: pb}
}

func (r *Repository) Count(ctx context.Context, filter view.Filter) (int, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	actionsTable := schema.CollectionActions
	cellsTable := schema.CollectionCells

	actionCreated := pbhelper.DotExpand(schema.CollectionActions, "created")
	actionStatus := pbhelper.DotExpand(schema.CollectionActions, schema.ActionSchema.Status)
	actionPlayer := pbhelper.DotExpand(schema.CollectionActions, schema.ActionSchema.Player)
	actionCell := pbhelper.DotExpand(schema.CollectionActions, schema.ActionSchema.Cell)

	cellId := pbhelper.DotExpand(schema.CollectionCells, schema.CellSchema.Id)
	cellType := pbhelper.DotExpand(schema.CollectionCells, schema.CellSchema.Type)

	q := pb.DB().
		Select("COUNT(*)").
		From(actionsTable).
		InnerJoin(
			cellsTable,
			dbx.NewExp(pbhelper.Eq(actionCell, cellId)),
		)

	buildQueryFromFilter(filter, q, filterColumns{
		ActionPlayerId: actionPlayer,
		ActionStatus:   actionStatus,
		CellType:       cellType,
		ActionCreated:  actionCreated,
	})

	var count int
	err := q.Row(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *Repository) GetActions(ctx context.Context, filter view.Filter, cursor *view.Cursor, actionsLimit int64, playerEventsLimit int) ([]*view.Action, bool, error) {
	if actionsLimit <= 0 || actionsLimit > 20 {
		return nil, false, errors.New("invalid limit")
	}

	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	actionRows, err := r.getActions(pb, filter, cursor, actionsLimit)
	if err != nil {
		return nil, false, err
	}

	if len(actionRows) == 0 {
		return nil, false, nil
	}

	resSize := min(len(actionRows), int(actionsLimit))

	actionIds := make([]string, resSize)
	usedItemsIdsMap := make(map[string]struct{})
	usedItemsIdsByActionMap := make(map[string][]string)
	for i := range resSize {
		actionIds[i] = actionRows[i].Id

		var state actionState
		err = json.Unmarshal(actionRows[i].State, &state)
		if err != nil {
			return nil, false, err
		}

		usedItemsIds := make([]string, len(state.UsedItems))
		for j, item := range state.UsedItems {
			usedItemsIds[j] = item.Id
			usedItemsIdsMap[item.Id] = struct{}{}
		}

		usedItemsIdsByActionMap[actionRows[i].Id] = usedItemsIds
	}

	usedItemsIds := make([]string, len(usedItemsIdsMap))
	i := 0
	for id := range usedItemsIdsMap {
		usedItemsIds[i] = id
		i++
	}

	playerEventsMap, err := r.getPlayerEventsByActionIDs(pb, actionIds, playerEventsLimit)
	if err != nil {
		return nil, false, err
	}

	usedItemsMap, err := r.getItemsByIDs(pb, usedItemsIds)
	if err != nil {
		return nil, false, err
	}

	res := make([]*view.Action, resSize)
	for i := range resSize {
		var playerEvents []*view.PlayerEvent
		if playerEventRows, ok := playerEventsMap[actionRows[i].Id]; ok {
			playerEvents = make([]*view.PlayerEvent, len(playerEventRows))
			for j, row := range playerEventRows {
				playerEvents[j] = row.toPlayerEvent()
			}
		}

		var usedItems []*view.Item
		if usedItemsIds, ok := usedItemsIdsByActionMap[actionRows[i].Id]; ok {
			usedItems = make([]*view.Item, len(usedItemsIds))
			for j, id := range usedItemsIds {
				if item, ok := usedItemsMap[id]; ok {
					usedItems[j] = item.toItem()
				}
			}
		}

		res[i] = actionRows[i].toAction(playerEvents, usedItems)
	}

	return res, len(actionRows) > int(actionsLimit), nil
}

func (r *Repository) getActions(pb core.App, filter view.Filter, cursor *view.Cursor, limit int64) ([]*actionRow, error) {
	actionsTable := schema.CollectionActions
	playersTable := schema.CollectionPlayers
	cellsTable := schema.CollectionCells
	activitiesTable := schema.CollectionActivities
	reviewsTable := schema.CollectionReviews

	actionId := pbhelper.DotExpand(schema.CollectionActions, schema.ActionSchema.Id)
	actionCreated := pbhelper.DotExpand(schema.CollectionActions, "created")
	actionStatus := pbhelper.DotExpand(schema.CollectionActions, schema.ActionSchema.Status)
	actionCellsPassed := pbhelper.DotExpand(schema.CollectionActions, schema.ActionSchema.CellsPassed)
	actionPlayer := pbhelper.DotExpand(schema.CollectionActions, schema.ActionSchema.Player)
	actionCell := pbhelper.DotExpand(schema.CollectionActions, schema.ActionSchema.Cell)
	actionActivity := pbhelper.DotExpand(schema.CollectionActions, schema.ActionSchema.Activity)
	actionReview := pbhelper.DotExpand(schema.CollectionActions, schema.ActionSchema.Review)
	actionStateColumn := pbhelper.DotExpand(schema.CollectionActions, schema.ActionSchema.State)

	playerId := pbhelper.DotExpand(schema.CollectionPlayers, schema.PlayerSchema.Id)
	playerName := pbhelper.DotExpand(schema.CollectionPlayers, schema.PlayerSchema.Name)
	playerAvatar := pbhelper.DotExpand(schema.CollectionPlayers, schema.PlayerSchema.Avatar)
	playerColor := pbhelper.DotExpand(schema.CollectionPlayers, schema.PlayerSchema.Color)

	cellId := pbhelper.DotExpand(schema.CollectionCells, schema.CellSchema.Id)
	cellName := pbhelper.DotExpand(schema.CollectionCells, schema.CellSchema.Name)
	cellType := pbhelper.DotExpand(schema.CollectionCells, schema.CellSchema.Type)

	activityId := pbhelper.DotExpand(schema.CollectionActivities, schema.ActivitySchema.Id)
	activityType := pbhelper.DotExpand(schema.CollectionActivities, schema.ActivitySchema.Type)
	activityName := pbhelper.DotExpand(schema.CollectionActivities, schema.ActivitySchema.Name)
	activitySlug := pbhelper.DotExpand(schema.CollectionActivities, schema.ActivitySchema.Slug)
	activityCover := pbhelper.DotExpand(schema.CollectionActivities, schema.ActivitySchema.Cover)
	activityCoverAlt := pbhelper.DotExpand(schema.CollectionActivities, schema.ActivitySchema.CoverAlt)
	activityCampaignTime := pbhelper.DotExpand(schema.CollectionActivities, schema.ActivitySchema.HltbCampaignTime)
	activityIgdbId := pbhelper.DotExpand(schema.CollectionActivities, schema.ActivitySchema.IdDb)
	activitySteamId := pbhelper.DotExpand(schema.CollectionActivities, schema.ActivitySchema.SteamAppId)
	activityHltbId := pbhelper.DotExpand(schema.CollectionActivities, schema.ActivitySchema.HltbId)

	reviewId := pbhelper.DotExpand(schema.CollectionReviews, schema.ReviewSchema.Id)
	reviewComment := pbhelper.DotExpand(schema.CollectionReviews, schema.ReviewSchema.Comment)
	reviewScore := pbhelper.DotExpand(schema.CollectionReviews, schema.ReviewSchema.Score)

	q := pb.DB().
		Select(
			actionId,
			actionCreated,
			actionStatus,
			actionCellsPassed,
			actionStateColumn,

			playerId+" as player_id",
			playerName+" as player_name",
			playerAvatar+" as player_avatar",
			playerColor+" as player_color",

			cellId+" as cell_id",
			cellName+" as cell_name",

			activityId+" as activity_id",
			activityType+" as activity_type",
			activityName+" as activity_name",
			activitySlug+" as activity_slug",
			activityCover+" as activity_cover",
			activityCoverAlt+" as activity_cover_alt",
			activityCampaignTime+" as activity_campaign_time",
			activityIgdbId+" as activity_igdb_id",
			activitySteamId+" as activity_steam_id",
			activityHltbId+" as activity_hltb_id",

			reviewId+" as review_id",
			reviewComment+" as review_comment",
			reviewScore+" as review_score",
		).
		From(actionsTable).
		InnerJoin(
			playersTable,
			dbx.NewExp(pbhelper.Eq(actionPlayer, playerId)),
		).
		InnerJoin(
			cellsTable,
			dbx.NewExp(pbhelper.Eq(actionCell, cellId)),
		).
		LeftJoin(
			activitiesTable,
			dbx.NewExp(pbhelper.Eq(actionActivity, activityId)),
		).
		LeftJoin(
			reviewsTable,
			dbx.NewExp(pbhelper.Eq(actionReview, reviewId)),
		).
		OrderBy(actionCreated+" DESC", actionId+" DESC").
		Limit(limit + 1)

	buildQueryFromFilter(filter, q, filterColumns{
		ActionPlayerId: actionPlayer,
		ActionStatus:   actionStatus,
		CellType:       cellType,
		ActionCreated:  actionCreated,
	})

	if cursor != nil {
		q.AndWhere(dbx.Or(
			dbx.NewExp(actionCreated+" < {:cursorCreated}", dbx.Params{
				"cursorCreated": cursor.Created,
			}),
			dbx.And(
				dbx.HashExp{
					actionCreated: cursor.Created,
				},
				dbx.NewExp(actionId+" < {:cursorId}", dbx.Params{
					"cursorId": cursor.Id,
				}),
			),
		))
	}

	var actionRows []*actionRow
	err := q.All(&actionRows)
	if err != nil {
		return nil, err
	}

	return actionRows, nil
}

func (r *Repository) getPlayerEventsByActionIDs(pb core.App, ids []string, limit int) (map[string][]*playerEventRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	var playerEventRows []*playerEventRow
	err := pb.DB().
		Select(
			schema.PlayerEventsSchema.Id,
			"created",
			schema.PlayerEventsSchema.Type,
			schema.PlayerEventsSchema.Action,
			schema.PlayerEventsSchema.Payload,
		).
		From(schema.CollectionPlayerEvents).
		Where(dbx.In(
			schema.PlayerEventsSchema.Action,
			pbhelper.SliceToAny(ids)...,
		)).
		OrderBy("created DESC").
		All(&playerEventRows)
	if err != nil {
		return nil, err
	}

	if len(playerEventRows) == 0 {
		return nil, nil
	}

	res := make(map[string][]*playerEventRow)
	for _, row := range playerEventRows {
		if len(row.Action) >= limit {
			continue
		}
		res[row.Action] = append(res[row.Action], row)
	}

	return res, nil
}

func (r *Repository) getItemsByIDs(pb core.App, ids []string) (map[string]*itemRow, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	var itemRows []*itemRow
	err := pb.DB().
		Select(
			schema.ItemSchema.Id,
			schema.ItemSchema.Name,
			schema.ItemSchema.Description,
			schema.ItemSchema.Icon,
		).
		From(schema.CollectionItems).
		Where(dbx.In(
			schema.ItemSchema.Id,
			pbhelper.SliceToAny(ids)...,
		)).
		All(&itemRows)
	if err != nil {
		return nil, err
	}

	if len(itemRows) == 0 {
		return nil, nil
	}

	res := make(map[string]*itemRow, len(itemRows))
	for _, row := range itemRows {
		res[row.Id] = row
	}

	return res, nil
}
