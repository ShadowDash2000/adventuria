package custom

import (
	"adventuria/internal/adventuria/actions"
	"adventuria/internal/adventuria/actions/custom/buy"
	"adventuria/internal/adventuria/actions/custom/complete_activity"
	"adventuria/internal/adventuria/actions/custom/deal/coins_for_item"
	"adventuria/internal/adventuria/actions/custom/done"
	"adventuria/internal/adventuria/actions/custom/drop"
	"adventuria/internal/adventuria/actions/custom/generate_wheel"
	"adventuria/internal/adventuria/actions/custom/refill_energy"
	"adventuria/internal/adventuria/actions/custom/refill_energy_full"
	"adventuria/internal/adventuria/actions/custom/refill_energy_partial"
	"adventuria/internal/adventuria/actions/custom/refresh_shop"
	"adventuria/internal/adventuria/actions/custom/reroll"
	"adventuria/internal/adventuria/actions/custom/roll_dice"
	"adventuria/internal/adventuria/actions/custom/roll_item"
	"adventuria/internal/adventuria/actions/custom/roll_item_on_cell"
	"adventuria/internal/adventuria/actions/custom/roll_wheel"
	rollWheelRepo "adventuria/internal/adventuria/actions/custom/roll_wheel/repository"
	"adventuria/internal/adventuria/actions/custom/start"
	actionsService "adventuria/internal/adventuria/actions/service"
	"adventuria/internal/adventuria/activities"
	"adventuria/internal/adventuria/board"
	cellsSerivce "adventuria/internal/adventuria/cells/service"
	"adventuria/internal/adventuria/inventories"
	itemsService "adventuria/internal/adventuria/items/service"
	itemsView "adventuria/internal/adventuria/items/service/view"
	"adventuria/internal/adventuria/player_actions"
	"adventuria/internal/adventuria/player_events"
	playerProgressService "adventuria/internal/adventuria/player_progress/service"
	"adventuria/internal/adventuria/players"
	"adventuria/internal/adventuria/reviews"
	"adventuria/internal/adventuria/settings"
)

func RegisterActions(
	cells *cellsSerivce.Cells,
	reviews *reviews.Reviews,
	players *players.Players,
	settings *settings.Settings,
	board *board.Board,
	actionsService *actionsService.Actions,
	items *itemsService.Items,
	itemsView *itemsView.Items,
	inventories *inventories.Inventories,
	rollWheelRepo *rollWheelRepo.Repository,
	activities *activities.Activities,
	doneResultCalculator *activities.DoneResultCalculator,
	dropResultCalculator *activities.DropResultCalculator,
	progressNotify *playerProgressService.PlayerProgressNotify,
	playerEvents *player_events.PlayerEvents,
	playerActions *player_actions.PlayerActions,
) {
	actions.Register(
		start.NewDef(),
		complete_activity.NewDef(doneResultCalculator, dropResultCalculator),
		done.NewDef(actionsService, cells, doneResultCalculator, reviews, progressNotify, playerEvents),
		drop.NewDef(dropResultCalculator, actionsService, reviews, players, settings, board, playerEvents),
		reroll.NewDef(reviews, actionsService),
		buy.NewDef(items, itemsView, inventories, playerActions),
		refresh_shop.NewActionRefreshShopDef(items, playerActions),
		roll_dice.NewDef(actionsService, board),
		roll_item.NewDef(actionsService, inventories, items),
		roll_item_on_cell.NewDef(cells, inventories, items),
		roll_wheel.NewDef(cells, rollWheelRepo),
		generate_wheel.NewDef(activities),
		coins_for_item.NewDef(inventories, items, playerActions),
		refill_energy.NewDef(),
		refill_energy_partial.NewDef(playerEvents),
		refill_energy_full.NewDef(playerEvents),
	)
}
