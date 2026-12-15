package custom

import (
	actionsService "adventuria/internal/adventuria/actions/service"
	"adventuria/internal/adventuria/activities"
	"adventuria/internal/adventuria/activity_filters"
	"adventuria/internal/adventuria/board"
	cellsService "adventuria/internal/adventuria/cells/service"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/effects/custom/add_game_genre"
	"adventuria/internal/adventuria/effects/custom/add_items_to_inventory"
	"adventuria/internal/adventuria/effects/custom/balance_change"
	"adventuria/internal/adventuria/effects/custom/change_activity_by_id"
	"adventuria/internal/adventuria/effects/custom/change_dices"
	"adventuria/internal/adventuria/effects/custom/change_game_price_filter"
	"adventuria/internal/adventuria/effects/custom/choose_activity"
	"adventuria/internal/adventuria/effects/custom/coins_for_all"
	"adventuria/internal/adventuria/effects/custom/create_default_shop"
	"adventuria/internal/adventuria/effects/custom/debuff_block"
	"adventuria/internal/adventuria/effects/custom/drop_block"
	"adventuria/internal/adventuria/effects/custom/drop_inventory"
	"adventuria/internal/adventuria/effects/custom/give_soap_on_jail_completion"
	"adventuria/internal/adventuria/effects/custom/give_wheel_on_done"
	"adventuria/internal/adventuria/effects/custom/give_wheel_on_new_lap"
	"adventuria/internal/adventuria/effects/custom/go_to_jail"
	"adventuria/internal/adventuria/effects/custom/jail_escape"
	"adventuria/internal/adventuria/effects/custom/no_coins_for_done"
	"adventuria/internal/adventuria/effects/custom/no_time_limit"
	"adventuria/internal/adventuria/effects/custom/paid_movement_in_radius"
	"adventuria/internal/adventuria/effects/custom/points_change"
	"adventuria/internal/adventuria/effects/custom/points_multiplier"
	"adventuria/internal/adventuria/effects/custom/price_multiplier"
	"adventuria/internal/adventuria/effects/custom/replace_dice_roll"
	"adventuria/internal/adventuria/effects/custom/reroll_block"
	"adventuria/internal/adventuria/effects/custom/reset_drops_counter"
	"adventuria/internal/adventuria/effects/custom/return_to_prev_cell"
	"adventuria/internal/adventuria/effects/custom/roll_reverse"
	"adventuria/internal/adventuria/effects/custom/safe_drop"
	"adventuria/internal/adventuria/effects/custom/save_from_hole"
	"adventuria/internal/adventuria/effects/custom/stats"
	"adventuria/internal/adventuria/effects/custom/stay_on_cell_after_done"
	"adventuria/internal/adventuria/effects/custom/teleport_to_closest_cell_by_type"
	"adventuria/internal/adventuria/effects/custom/teleport_to_random_cell"
	"adventuria/internal/adventuria/genres/service"
	"adventuria/internal/adventuria/inventories"
	itemsService "adventuria/internal/adventuria/items/service"
	"adventuria/internal/adventuria/outboxes"
	"adventuria/internal/adventuria/player_actions"
	"adventuria/internal/adventuria/player_events"
	playerProgressService "adventuria/internal/adventuria/player_progress/service"
)

func RegisterEffects(
	actions *actionsService.Actions,
	cells *cellsService.Cells,
	genres *genresservice.Genres,
	inventories *inventories.Inventories,
	items *itemsService.Items,
	activities *activities.Activities,
	progress *playerProgressService.PlayerProgress,
	progressNotify *playerProgressService.PlayerProgressNotify,
	outboxes *outboxes.Outboxes,
	board *board.Board,
	playerEvents *player_events.PlayerEvents,
	playerActions *player_actions.PlayerActions,
) {
	effects.Register(
		add_game_genre.NewDef(actions, genres, activities),
		add_items_to_inventory.NewDef(inventories, items),
		points_multiplier.NewDef(),
		change_dices.NewDef(),
		change_activity_by_id.NewDef(actions, activities, playerEvents),
		change_game_price_filter.NewDef(actions, activities),
		choose_activity.NewDef(actions, activities, playerEvents),
		coins_for_all.NewDef(progress, progressNotify, outboxes),
		balance_change.NewDef(),
		debuff_block.NewDef(),
		price_multiplier.NewDef(),
		drop_block.NewDef(),
		drop_inventory.NewDef(inventories),
		go_to_jail.NewDef(actions, board),
		jail_escape.NewDef(),
		no_coins_for_done.NewDef(),
		no_time_limit.NewDef(actions, activities),
		paid_movement_in_radius.NewDef(actions, cells, board),
		points_change.NewDef(),
		replace_dice_roll.NewDef(),
		reroll_block.NewDef(),
		return_to_prev_cell.NewDef(actions, board, cells),
		roll_reverse.NewDef(),
		safe_drop.NewDef(),
		save_from_hole.NewDef(cells),
		stay_on_cell_after_done.NewDef(actions),
		teleport_to_random_cell.NewDef(actions, cells, board),
		teleport_to_closest_cell_by_type.NewDef(actions, board),
		reset_drops_counter.NewDef(),
		create_default_shop.NewDef(items, playerActions),
	)
}

func RegisterPersistentEffects(
	activityFilters *activity_filters.ActivityFilters,
	progressNotify *playerProgressService.PlayerProgressNotify,
	inventories *inventories.Inventories,
) {
	effects.RegisterPersistent(
		give_wheel_on_done.NewDef(progressNotify),
		give_wheel_on_new_lap.NewDef(progressNotify),
		stats.NewDef(activityFilters),
		give_soap_on_jail_completion.NewDef(inventories),
	)
}
