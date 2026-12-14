package adventuria

import (
	"adventuria/internal/adventuria/action_events"
	customActionEvents "adventuria/internal/adventuria/action_events/custom"
	customActions "adventuria/internal/adventuria/actions/custom"
	"adventuria/internal/adventuria/activities"
	customCells "adventuria/internal/adventuria/cells/custom"
	cellRepo "adventuria/internal/adventuria/cells/repository"
	customEffects "adventuria/internal/adventuria/effects/custom"
	effectsRepo "adventuria/internal/adventuria/effects/repository"
	customBehaviors "adventuria/internal/adventuria/npcs/behaviors/custom"
	customOutboxes "adventuria/internal/adventuria/outboxes/custom"
	customPlayerActions "adventuria/internal/adventuria/player_actions/custom"
	customPlayerEvents "adventuria/internal/adventuria/player_events/custom"
	progressRepo "adventuria/internal/adventuria/player_progress/repository"
	customPlayerTasks "adventuria/internal/adventuria/player_tasks/custom"
	"adventuria/internal/adventuria/stream_tracker"
	"context"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func (g *Game) init(ctx context.Context, pb core.App) (*Registry, error) {
	registry := NewRegistry(pb, pb.Logger())

	_, err := registry.Settings().InitDefault(ctx)
	if err != nil {
		return nil, err
	}

	g.eventsSubscriber = registry.EventsSubscriber()
	g.settings = registry.Settings()
	g.players = registry.Players()
	g.playerInfo = registry.PlayerInfo()
	g.playerProgress = registry.PlayerProgress()
	g.cells = registry.Cells()
	g.npc = registry.NPCs()
	g.actions = registry.Actions()
	g.inventories = registry.Inventories()
	g.effects = registry.Effects()
	g.worlds = registry.Worlds()
	g.board = registry.Board()
	g.playersLocker = registry.PlayersLocker()
	g.playerFactory = registry.PlayerFactory()
	g.playerActions = registry.PlayerActions()
	g.webp = registry.WebP()

	customCells.RegisterCells(
		registry.ActivityFilters(),
		registry.Items(),
		registry.Cells(),
		registry.Actions(),
		registry.Board(),
		registry.PlayerActions(),
	)

	customActionEvents.RegisterActionEvents(
		registry.Items(),
		registry.PlayerActions(),
	)

	customEffects.RegisterEffects(
		registry.Actions(),
		registry.Cells(),
		registry.Genres(),
		registry.Inventories(),
		registry.Items(),
		registry.Activities(),
		registry.PlayerProgress(),
		registry.PlayerProgressNotify(),
		registry.Outboxes(),
		registry.Board(),
		registry.PlayerEvents(),
		registry.PlayerActions(),
	)

	customEffects.RegisterPersistentEffects(
		registry.ActivityFilters(),
		registry.PlayerProgressNotify(),
		registry.Inventories(),
	)

	customActions.RegisterActions(
		registry.Cells(),
		registry.Reviews(),
		registry.Players(),
		registry.Settings(),
		registry.Board(),
		registry.Actions(),
		registry.Items(),
		registry.ItemsView(),
		registry.Inventories(),
		registry.RollWheelRepo(),
		registry.Activities(),
		registry.DoneResultCalculator(),
		registry.DropResultCalculator(),
		registry.PlayerProgressNotify(),
		registry.PlayerEvents(),
		registry.PlayerActions(),
	)

	customOutboxes.RegisterOutboxes(
		registry.PlayerProgress(),
		registry.Actions(),
		registry.PlayerEvents(),
		registry.PlayersLocker(),
	)

	customPlayerEvents.RegisterPlayerEvents()

	customPlayerTasks.RegisterPlayerTasks()

	customBehaviors.RegisterNPCBehaviors(
		registry.Board(),
	)

	customPlayerActions.RegisterPlayerActions()

	// background tasks
	registry.Outboxes().Start(ctx)
	pb.OnBootstrapClear().BindFunc(func(e *core.BootstrapEvent) error {
		registry.Outboxes().Stop()
		return e.Next()
	})

	err = registry.StreamTracker().Start(ctx)
	if err != nil {
		return nil, err
	}

	// hooks
	g.bindHooks(ctx, pb)
	cellRepo.BindHooks(pb)
	effectsRepo.BindHooks(pb)
	action_events.BindHooks(pb)
	activities.BindHooks(pb, registry.RelationRepo())
	stream_tracker.BindHooks(pb, registry.StreamTracker())
	progressRepo.BindHooks(
		pb,
		registry.SettingsRepo(),
		registry.PlayerInfoRepo(),
		registry.PlayerProgressNotifyRepo(),
	)

	// crons
	g.registerCrons(ctx, pb, registry)

	return registry, nil
}
