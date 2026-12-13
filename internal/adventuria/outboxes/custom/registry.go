package custom

import (
	actionsService "adventuria/internal/adventuria/actions/service"
	"adventuria/internal/adventuria/outboxes"
	"adventuria/internal/adventuria/outboxes/custom/change_balance"
	"adventuria/internal/adventuria/outboxes/custom/change_energy"
	"adventuria/internal/adventuria/player_events"
	playerProgressService "adventuria/internal/adventuria/player_progress/service"
	"adventuria/pkg/locker"
)

func RegisterOutboxes(
	progress *playerProgressService.PlayerProgress,
	actions *actionsService.Actions,
	playerEvents *player_events.PlayerEvents,
	playersLocker *locker.Locker[string],
) {
	outboxes.Register(
		change_balance.NewDef(progress),
		change_energy.NewDef(playersLocker, progress, actions, playerEvents),
	)
}
