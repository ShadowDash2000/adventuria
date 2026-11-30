package custom

import (
	"adventuria/internal/adventuria/action_events"
	"adventuria/internal/adventuria/action_events/custom/casino"
	"adventuria/internal/adventuria/action_events/custom/coins_for_item_dealer"
	itemsService "adventuria/internal/adventuria/items/service"
	"adventuria/internal/adventuria/player_actions"
)

func RegisterActionEvents(
	items *itemsService.Items,
	playerActions *player_actions.PlayerActions,
) {
	action_events.Register(
		casino.NewDef(items, playerActions),
		coins_for_item_dealer.NewDef(items, playerActions),
	)
}
