package custom

import (
	actionsService "adventuria/internal/adventuria/actions/service"
	"adventuria/internal/adventuria/activity_filters"
	"adventuria/internal/adventuria/board"
	"adventuria/internal/adventuria/cells"
	"adventuria/internal/adventuria/cells/custom/activity"
	"adventuria/internal/adventuria/cells/custom/energy_refill"
	"adventuria/internal/adventuria/cells/custom/jail"
	"adventuria/internal/adventuria/cells/custom/roll_item"
	"adventuria/internal/adventuria/cells/custom/shop"
	"adventuria/internal/adventuria/cells/custom/shop_fixed"
	"adventuria/internal/adventuria/cells/custom/start"
	"adventuria/internal/adventuria/cells/custom/teleport"
	cellsService "adventuria/internal/adventuria/cells/service"
	itemsService "adventuria/internal/adventuria/items/service"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_actions"
)

func RegisterCells(
	activityFilters *activity_filters.ActivityFilters,
	items *itemsService.Items,
	cellsService *cellsService.Cells,
	actions *actionsService.Actions,
	board *board.Board,
	playerActions *player_actions.PlayerActions,
) {
	cells.Register(
		start.NewDef(),
		activity.NewDef(
			model.ActivityTypeGame, activityFilters,
			"wheel", "activity", "game",
		),
		activity.NewDef(
			model.ActivityTypeMovie, activityFilters,
			"wheel", "activity",
		),
		activity.NewDef(
			model.ActivityTypeGym, activityFilters,
			"wheel", "activity",
		),
		activity.NewDef(
			model.ActivityTypeKaraoke, activityFilters,
			"wheel", "activity",
		),
		jail.NewDef(
			activityFilters,
			"wheel", "activity", "game",
		),
		roll_item.NewDef(items, "wheel"),
		shop_fixed.NewDef(
			cells.CellTypeCasino, "casino",
			items, playerActions,
			"shop",
		),
		shop.NewDef(
			cells.CellTypeShop, "buffet", model.ItemTypeBuff,
			items, playerActions,
			"shop",
		),
		teleport.NewDef(cellsService, board, actions),
		energy_refill.NewDef(playerActions),
	)
}
