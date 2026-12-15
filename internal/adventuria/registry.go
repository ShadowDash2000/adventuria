package adventuria

import (
	"adventuria/internal/adventuria/action_events"
	actionEventsRepo "adventuria/internal/adventuria/action_events/repository"
	rollWheelRepo "adventuria/internal/adventuria/actions/custom/roll_wheel/repository"
	actionsRepo "adventuria/internal/adventuria/actions/repository"
	actionsViewRepo "adventuria/internal/adventuria/actions/repository/view"
	actionsService "adventuria/internal/adventuria/actions/service"
	actionsView "adventuria/internal/adventuria/actions/service/view"
	"adventuria/internal/adventuria/activities"
	activitiesRepo "adventuria/internal/adventuria/activities/repository"
	"adventuria/internal/adventuria/activity_filters"
	activityFiltersRepo "adventuria/internal/adventuria/activity_filters/repository"
	"adventuria/internal/adventuria/board"
	"adventuria/internal/adventuria/board/actors"
	"adventuria/internal/adventuria/board/actors/npc"
	"adventuria/internal/adventuria/board/actors/player"
	actorsRepo "adventuria/internal/adventuria/board/actors/repository"
	boardRepo "adventuria/internal/adventuria/board/repository"
	cellsRepo "adventuria/internal/adventuria/cells/repository"
	cellsViewRepo "adventuria/internal/adventuria/cells/repository/view"
	cellsService "adventuria/internal/adventuria/cells/service"
	cellsView "adventuria/internal/adventuria/cells/service/view"
	"adventuria/internal/adventuria/companies"
	companiesRepo "adventuria/internal/adventuria/companies/repository"
	"adventuria/internal/adventuria/completed_activities"
	completedActivitiesRepo "adventuria/internal/adventuria/completed_activities/repository"
	"adventuria/internal/adventuria/effects"
	effectsRepo "adventuria/internal/adventuria/effects/repository"
	"adventuria/internal/adventuria/event_stats"
	eventStatsRepo "adventuria/internal/adventuria/event_stats/repository"
	"adventuria/internal/adventuria/filesystem"
	filesystemRepo "adventuria/internal/adventuria/filesystem/repository"
	"adventuria/internal/adventuria/game_types"
	gameTypesRepo "adventuria/internal/adventuria/game_types/repository"
	"adventuria/internal/adventuria/games/cheapshark"
	cheapSharkRepo "adventuria/internal/adventuria/games/cheapshark/repository"
	"adventuria/internal/adventuria/games/github"
	githubRepo "adventuria/internal/adventuria/games/github/repository"
	"adventuria/internal/adventuria/games/how_long_to_beat"
	hltbRepo "adventuria/internal/adventuria/games/how_long_to_beat/repository"
	"adventuria/internal/adventuria/games/igdb"
	igdbRepo "adventuria/internal/adventuria/games/igdb/repository"
	"adventuria/internal/adventuria/games/steam_spy"
	steamSpyRepo "adventuria/internal/adventuria/games/steam_spy/repository"
	"adventuria/internal/adventuria/genres/repository"
	"adventuria/internal/adventuria/genres/repository/view"
	"adventuria/internal/adventuria/genres/service"
	"adventuria/internal/adventuria/genres/service/view"
	"adventuria/internal/adventuria/inventories"
	inventoriesRepo "adventuria/internal/adventuria/inventories/repository"
	itemsRepo "adventuria/internal/adventuria/items/repository"
	itemsViewRepo "adventuria/internal/adventuria/items/repository/view"
	itemsService "adventuria/internal/adventuria/items/service"
	itemsView "adventuria/internal/adventuria/items/service/view"
	"adventuria/internal/adventuria/npcs"
	"adventuria/internal/adventuria/npcs/behaviors"
	npcsRepo "adventuria/internal/adventuria/npcs/repository"
	"adventuria/internal/adventuria/outboxes"
	outboxesRepo "adventuria/internal/adventuria/outboxes/repository"
	"adventuria/internal/adventuria/platforms"
	platformsRepo "adventuria/internal/adventuria/platforms/repository"
	"adventuria/internal/adventuria/player_actions"
	playerActionsRepo "adventuria/internal/adventuria/player_actions/repository"
	"adventuria/internal/adventuria/player_events"
	playerEventsRepo "adventuria/internal/adventuria/player_events/repository"
	"adventuria/internal/adventuria/player_info"
	playerInfoRepo "adventuria/internal/adventuria/player_info/repository"
	progressRepo "adventuria/internal/adventuria/player_progress/repository"
	progressViewRepo "adventuria/internal/adventuria/player_progress/repository/view"
	progressService "adventuria/internal/adventuria/player_progress/service"
	progressView "adventuria/internal/adventuria/player_progress/service/view"
	"adventuria/internal/adventuria/player_stats"
	playerStatsRepo "adventuria/internal/adventuria/player_stats/repository"
	"adventuria/internal/adventuria/players"
	playersRepo "adventuria/internal/adventuria/players/repository"
	"adventuria/internal/adventuria/reviews"
	reviewsRepo "adventuria/internal/adventuria/reviews/repository"
	"adventuria/internal/adventuria/reviews_files"
	reviewsStorageRepo "adventuria/internal/adventuria/reviews_files/repository"
	"adventuria/internal/adventuria/scope"
	"adventuria/internal/adventuria/seasons"
	seasonsRepo "adventuria/internal/adventuria/seasons/repository"
	"adventuria/internal/adventuria/settings"
	settingsRepo "adventuria/internal/adventuria/settings/repository"
	"adventuria/internal/adventuria/stream_tracker"
	streamTrackerRepo "adventuria/internal/adventuria/stream_tracker/repository"
	"adventuria/internal/adventuria/tags"
	tagsRepo "adventuria/internal/adventuria/tags/repository"
	"adventuria/internal/adventuria/themes"
	themesRepo "adventuria/internal/adventuria/themes/repository"
	"adventuria/internal/adventuria/webp"
	worldsRepo "adventuria/internal/adventuria/worlds/repository"
	worldsViewRepo "adventuria/internal/adventuria/worlds/repository/view"
	worldsService "adventuria/internal/adventuria/worlds/service"
	worldsView "adventuria/internal/adventuria/worlds/service/view"
	"adventuria/pkg/locker"
	"log/slog"
	"os"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type Registry struct {
	pb            core.App
	logger        *slog.Logger
	playersLocker *locker.Locker[string]

	// repos
	seasonsRepo             *seasonsRepo.Repository
	settingsRepo            *settingsRepo.Repository
	cellsRepo               *cellsRepo.Repository
	cellsViewRepo           *cellsViewRepo.Repository
	worldsRepo              *worldsRepo.Repository
	worldsViewRepo          *worldsViewRepo.Repository
	actionsRepo             *actionsRepo.Repository
	actionsViewRepo         *actionsViewRepo.Repository
	progressRepo            *progressRepo.Repository
	progressNotifyRepo      *progressRepo.Notify
	progressViewRepo        *progressViewRepo.Repository
	playersRepo             *playersRepo.Repository
	playerStatsRepo         *playerStatsRepo.Repository
	inventoriesRepo         *inventoriesRepo.Repository
	inventoriesNotifyRepo   *inventoriesRepo.Notify
	effectsRepo             *effectsRepo.Repository
	activitiesRepo          *activitiesRepo.Repository
	activityFiltersRepo     *activityFiltersRepo.Repository
	itemsRepo               *itemsRepo.Repository
	itemsViewRepo           *itemsViewRepo.Repository
	genresRepo              *genresrepository.Repository
	genresViewRepo          *genresviewrepository.Repository
	reviewsRepo             *reviewsRepo.Repository
	reviewsFilesRepo        *reviewsStorageRepo.Repository
	rollWheelRepo           *rollWheelRepo.Repository
	outboxesRepo            *outboxesRepo.Repository
	relationRepo            *activitiesRepo.RelationRepository
	eventStatsRepo          *eventStatsRepo.Repository
	eventStatsCachedRepo    *eventStatsRepo.CachedRepository
	streamTrackerRepo       *streamTrackerRepo.Repository
	platformsRepo           *platformsRepo.Repository
	companiesRepo           *companiesRepo.Repository
	tagsRepo                *tagsRepo.Repository
	themesRepo              *themesRepo.Repository
	gameTypesRepo           *gameTypesRepo.Repository
	hltbRepo                *hltbRepo.Repository
	hltbRemoteRepo          *hltbRepo.RemoteRepository
	steamSpyRepo            *steamSpyRepo.Repository
	steamSpyRemoteRepo      *steamSpyRepo.RemoteRepository
	cheapSharkRepo          *cheapSharkRepo.Repository
	cheapSharkRemoteRepo    *cheapSharkRepo.RemoteRepository
	githubRepo              *githubRepo.Repository
	igdbRepo                *igdbRepo.Repository
	igdbRemoteRepo          *igdbRepo.RemoteRepository
	actionEventsRepo        *actionEventsRepo.Repository
	npcRepo                 *npcsRepo.Repository
	npcNotifyRepo           *npcsRepo.Notify
	completedActivitiesRepo *completedActivitiesRepo.Repository
	playerEventsRepo        *playerEventsRepo.Repository
	playerInfoRepo          *playerInfoRepo.Repository
	boardNotifyRepo         *boardRepo.Notify
	actorsRepo              *actorsRepo.Repository
	playerActionsRepo       *playerActionsRepo.Repository
	filesystemPbRepo        *filesystemRepo.PocketBase

	// services
	seasons              *seasons.Seasons
	settings             *settings.Settings
	worlds               *worldsService.Worlds
	worldsView           *worldsView.Worlds
	cells                *cellsService.Cells
	cellsView            *cellsView.Cells
	actions              *actionsService.Actions
	actionsView          *actionsView.Actions
	progress             *progressService.PlayerProgress
	progressNotify       *progressService.PlayerProgressNotify
	progressView         *progressView.PlayerProgress
	players              *players.Players
	playerStats          *player_stats.PlayerStats
	effects              *effects.Effects
	inventories          *inventories.Inventories
	inventoriesNotify    *inventories.Notify
	activities           *activities.Activities
	activityFilters      *activity_filters.ActivityFilters
	items                *itemsService.Items
	itemsView            *itemsView.Items
	board                *board.Board
	boardNotify          *board.Notify
	genres               *genresservice.Genres
	genresView           *genresview.Genres
	reviews              *reviews.Reviews
	reviewsFiles         *reviews_files.ReviewsFiles
	outboxes             *outboxes.Outboxes
	eventStats           *event_stats.EventStats
	streamTracker        *stream_tracker.StreamTracker
	platforms            *platforms.Platforms
	companies            *companies.Companies
	tags                 *tags.Tags
	themes               *themes.Themes
	gameTypes            *game_types.GameTypes
	hltb                 *how_long_to_beat.HowLongToBeat
	steamSpy             *steam_spy.SteamSpy
	cheapShark           *cheapshark.CheapShark
	github               *github.Github
	igdb                 *igdb.IGDB
	actionEvents         *action_events.ActionEvents
	npc                  *npcs.NPCs
	npcNotify            *npcs.Notify
	completedActivities  *completed_activities.Query
	doneResultCalculator *activities.DoneResultCalculator
	dropResultCalculator *activities.DropResultCalculator
	playerEvents         *player_events.PlayerEvents
	playerInfo           *player_info.PlayerInfo
	eventsSubscriber     *scope.EventsSubscriber
	playerFactory        *player.Factory
	npcFactory           *npc.Factory
	actors               *actors.Actors
	behaviors            *behaviors.Behaviors
	playerActions        *player_actions.PlayerActions
	filesystem           *filesystem.Filesystem
	webp                 *webp.WebP
}

func NewRegistry(pb core.App, logger *slog.Logger) *Registry {
	return &Registry{
		pb:            pb,
		logger:        logger,
		playersLocker: locker.New[string](),
	}
}

func (r *Registry) PlayersLocker() *locker.Locker[string] {
	return r.playersLocker
}

func (r *Registry) SeasonsRepo() *seasonsRepo.Repository {
	if r.seasonsRepo == nil {
		r.seasonsRepo = seasonsRepo.NewRepository(r.pb)
	}
	return r.seasonsRepo
}

func (r *Registry) SettingsRepo() *settingsRepo.Repository {
	if r.settingsRepo == nil {
		r.settingsRepo = settingsRepo.NewRepository(r.pb)
	}
	return r.settingsRepo
}

func (r *Registry) CellsRepo() *cellsRepo.Repository {
	if r.cellsRepo == nil {
		r.cellsRepo = cellsRepo.NewRepository(r.pb)
	}
	return r.cellsRepo
}

func (r *Registry) CellsViewRepo() *cellsViewRepo.Repository {
	if r.cellsViewRepo == nil {
		r.cellsViewRepo = cellsViewRepo.NewRepository(r.pb)
	}
	return r.cellsViewRepo
}

func (r *Registry) WorldsRepo() *worldsRepo.Repository {
	if r.worldsRepo == nil {
		r.worldsRepo = worldsRepo.NewRepository(r.pb)
	}
	return r.worldsRepo
}

func (r *Registry) WorldsViewRepo() *worldsViewRepo.Repository {
	if r.worldsViewRepo == nil {
		r.worldsViewRepo = worldsViewRepo.NewRepository(r.pb)
	}
	return r.worldsViewRepo
}

func (r *Registry) ActionsRepo() *actionsRepo.Repository {
	if r.actionsRepo == nil {
		r.actionsRepo = actionsRepo.NewRepository(r.pb)
	}
	return r.actionsRepo
}

func (r *Registry) ActionsViewRepo() *actionsViewRepo.Repository {
	if r.actionsViewRepo == nil {
		r.actionsViewRepo = actionsViewRepo.NewRepository(r.pb)
	}
	return r.actionsViewRepo
}

func (r *Registry) PlayerProgressRepo() *progressRepo.Repository {
	if r.progressRepo == nil {
		r.progressRepo = progressRepo.NewRepository(r.pb)
	}
	return r.progressRepo
}

func (r *Registry) PlayerProgressNotifyRepo() *progressRepo.Notify {
	if r.progressNotifyRepo == nil {
		r.progressNotifyRepo = progressRepo.NewRepositoryNotify(r.pb)
	}
	return r.progressNotifyRepo
}

func (r *Registry) PlayerProgressViewRepo() *progressViewRepo.Repository {
	if r.progressViewRepo == nil {
		r.progressViewRepo = progressViewRepo.NewRepository(r.pb)
	}
	return r.progressViewRepo
}

func (r *Registry) PlayersRepo() *playersRepo.Repository {
	if r.playersRepo == nil {
		r.playersRepo = playersRepo.NewRepository(r.pb)
	}
	return r.playersRepo
}

func (r *Registry) PlayerStatsRepo() *playerStatsRepo.Repository {
	if r.playerStatsRepo == nil {
		r.playerStatsRepo = playerStatsRepo.NewRepository(r.pb)
	}
	return r.playerStatsRepo
}

func (r *Registry) InventoriesRepo() *inventoriesRepo.Repository {
	if r.inventoriesRepo == nil {
		r.inventoriesRepo = inventoriesRepo.NewRepository(r.pb)
	}
	return r.inventoriesRepo
}

func (r *Registry) InventoriesNotifyRepo() *inventoriesRepo.Notify {
	if r.inventoriesNotifyRepo == nil {
		r.inventoriesNotifyRepo = inventoriesRepo.NewRepositoryNotify(r.pb)
	}
	return r.inventoriesNotifyRepo
}

func (r *Registry) EffectsRepo() *effectsRepo.Repository {
	if r.effectsRepo == nil {
		r.effectsRepo = effectsRepo.NewRepository(r.pb)
	}
	return r.effectsRepo
}

func (r *Registry) ActivitiesRepo() *activitiesRepo.Repository {
	if r.activitiesRepo == nil {
		r.activitiesRepo = activitiesRepo.NewRepository(r.pb)
	}
	return r.activitiesRepo
}

func (r *Registry) ActivityFiltersRepo() *activityFiltersRepo.Repository {
	if r.activityFiltersRepo == nil {
		r.activityFiltersRepo = activityFiltersRepo.NewRepository(r.pb)
	}
	return r.activityFiltersRepo
}

func (r *Registry) ItemsRepo() *itemsRepo.Repository {
	if r.itemsRepo == nil {
		r.itemsRepo = itemsRepo.NewRepository(r.pb)
	}
	return r.itemsRepo
}

func (r *Registry) ItemsViewRepo() *itemsViewRepo.Repository {
	if r.itemsViewRepo == nil {
		r.itemsViewRepo = itemsViewRepo.NewRepository(r.pb)
	}
	return r.itemsViewRepo
}

func (r *Registry) GenresRepo() *genresrepository.Repository {
	if r.genresRepo == nil {
		r.genresRepo = genresrepository.NewRepository(r.pb)
	}
	return r.genresRepo
}

func (r *Registry) GenresViewRepo() *genresviewrepository.Repository {
	if r.genresViewRepo == nil {
		r.genresViewRepo = genresviewrepository.NewRepository(r.pb)
	}
	return r.genresViewRepo
}

func (r *Registry) ReviewsRepo() *reviewsRepo.Repository {
	if r.reviewsRepo == nil {
		r.reviewsRepo = reviewsRepo.NewRepository(r.pb)
	}
	return r.reviewsRepo
}

func (r *Registry) ReviewsFilesRepo() *reviewsStorageRepo.Repository {
	if r.reviewsFilesRepo == nil {
		r.reviewsFilesRepo = reviewsStorageRepo.NewRepository(r.pb)
	}
	return r.reviewsFilesRepo
}

func (r *Registry) RollWheelRepo() *rollWheelRepo.Repository {
	if r.rollWheelRepo == nil {
		r.rollWheelRepo = rollWheelRepo.NewRepository(r.pb)
	}
	return r.rollWheelRepo
}

func (r *Registry) OutboxesRepo() *outboxesRepo.Repository {
	if r.outboxesRepo == nil {
		r.outboxesRepo = outboxesRepo.NewRepository(r.pb)
	}
	return r.outboxesRepo
}

func (r *Registry) RelationRepo() *activitiesRepo.RelationRepository {
	if r.relationRepo == nil {
		r.relationRepo = activitiesRepo.NewRelationRepository(r.pb)
	}
	return r.relationRepo
}

func (r *Registry) EventStatsRepo() *eventStatsRepo.Repository {
	if r.eventStatsRepo == nil {
		r.eventStatsRepo = eventStatsRepo.NewRepository(r.pb, r.SeasonsRepo(), r.PlayerStatsRepo())
	}
	return r.eventStatsRepo
}

func (r *Registry) EventStatsCachedRepo() *eventStatsRepo.CachedRepository {
	if r.eventStatsCachedRepo == nil {
		r.eventStatsCachedRepo = eventStatsRepo.NewCachedRepository(r.EventStatsRepo())
	}
	return r.eventStatsCachedRepo
}

func (r *Registry) StreamTrackerRepo() *streamTrackerRepo.Repository {
	if r.streamTrackerRepo == nil {
		r.streamTrackerRepo = streamTrackerRepo.NewRepository(r.pb)
	}
	return r.streamTrackerRepo
}

func (r *Registry) PlatformsRepo() *platformsRepo.Repository {
	if r.platformsRepo == nil {
		r.platformsRepo = platformsRepo.NewRepository(r.pb)
	}
	return r.platformsRepo
}

func (r *Registry) CompaniesRepo() *companiesRepo.Repository {
	if r.companiesRepo == nil {
		r.companiesRepo = companiesRepo.NewRepository(r.pb)
	}
	return r.companiesRepo
}

func (r *Registry) TagsRepo() *tagsRepo.Repository {
	if r.tagsRepo == nil {
		r.tagsRepo = tagsRepo.NewRepository(r.pb)
	}
	return r.tagsRepo
}

func (r *Registry) ThemesRepo() *themesRepo.Repository {
	if r.themesRepo == nil {
		r.themesRepo = themesRepo.NewRepository(r.pb)
	}
	return r.themesRepo
}

func (r *Registry) GameTypesRepo() *gameTypesRepo.Repository {
	if r.gameTypesRepo == nil {
		r.gameTypesRepo = gameTypesRepo.NewRepository(r.pb)
	}
	return r.gameTypesRepo
}

func (r *Registry) HltbRepo() *hltbRepo.Repository {
	if r.hltbRepo == nil {
		r.hltbRepo = hltbRepo.NewRepository(r.pb)
	}
	return r.hltbRepo
}

func (r *Registry) HltbRemoteRepo() *hltbRepo.RemoteRepository {
	if r.hltbRemoteRepo == nil {
		r.hltbRemoteRepo = hltbRepo.NewRemoteRepository(r.GithubRepo())
	}
	return r.hltbRemoteRepo
}

func (r *Registry) SteamSpyRepo() *steamSpyRepo.Repository {
	if r.steamSpyRepo == nil {
		r.steamSpyRepo = steamSpyRepo.NewRepository(r.pb)
	}
	return r.steamSpyRepo
}

func (r *Registry) SteamSpyRemoteRepo() *steamSpyRepo.RemoteRepository {
	if r.steamSpyRemoteRepo == nil {
		r.steamSpyRemoteRepo = steamSpyRepo.NewRemoteRepository(r.GithubRepo())
	}
	return r.steamSpyRemoteRepo
}

func (r *Registry) CheapSharkRepo() *cheapSharkRepo.Repository {
	if r.cheapSharkRepo == nil {
		r.cheapSharkRepo = cheapSharkRepo.NewRepository(r.pb)
	}
	return r.cheapSharkRepo
}

func (r *Registry) CheapSharkRemoteRepo() *cheapSharkRepo.RemoteRepository {
	if r.cheapSharkRemoteRepo == nil {
		r.cheapSharkRemoteRepo = cheapSharkRepo.NewRemoteRepository(r.GithubRepo())
	}
	return r.cheapSharkRemoteRepo
}

func (r *Registry) GithubRepo() *githubRepo.Repository {
	if r.githubRepo == nil {
		r.githubRepo = githubRepo.NewRepository()
	}
	return r.githubRepo
}

func (r *Registry) IGDBRepo() *igdbRepo.Repository {
	if r.igdbRepo == nil {
		r.igdbRepo = igdbRepo.NewRepository(r.pb)
	}
	return r.igdbRepo
}

func (r *Registry) IGDBRemoteRepo() *igdbRepo.RemoteRepository {
	twitchClientId, _ := os.LookupEnv("TWITCH_CLIENT_ID")
	twitchClientSecret, _ := os.LookupEnv("TWITCH_CLIENT_SECRET")

	if r.igdbRemoteRepo == nil {
		r.igdbRemoteRepo = igdbRepo.NewRemoteRepository(twitchClientId, twitchClientSecret)
	}
	return r.igdbRemoteRepo
}

func (r *Registry) ActionEventsRepo() *actionEventsRepo.Repository {
	if r.actionEventsRepo == nil {
		r.actionEventsRepo = actionEventsRepo.NewRepository(r.pb)
	}
	return r.actionEventsRepo
}

func (r *Registry) NPCsRepo() *npcsRepo.Repository {
	if r.npcRepo == nil {
		r.npcRepo = npcsRepo.NewRepository(r.pb, r.EffectsRepo(), r.ActionEventsRepo())
	}
	return r.npcRepo
}

func (r *Registry) NPCsNotifyRepo() *npcsRepo.Notify {
	if r.npcNotifyRepo == nil {
		r.npcNotifyRepo = npcsRepo.NewRepositoryNotify(r.pb)
	}
	return r.npcNotifyRepo
}

func (r *Registry) CompletedActivitiesRepo() *completedActivitiesRepo.Repository {
	if r.completedActivitiesRepo == nil {
		r.completedActivitiesRepo = completedActivitiesRepo.NewRepository(r.pb)
	}
	return r.completedActivitiesRepo
}

func (r *Registry) PlayerEventsRepo() *playerEventsRepo.Repository {
	if r.playerEventsRepo == nil {
		r.playerEventsRepo = playerEventsRepo.NewRepository(r.pb)
	}
	return r.playerEventsRepo
}

func (r *Registry) PlayerInfoRepo() *playerInfoRepo.Repository {
	if r.playerInfoRepo == nil {
		r.playerInfoRepo = playerInfoRepo.NewRepository(r.pb)
	}
	return r.playerInfoRepo
}

func (r *Registry) BoardNotifyRepo() *boardRepo.Notify {
	if r.boardNotifyRepo == nil {
		r.boardNotifyRepo = boardRepo.NewRepositoryNotify(r.pb)
	}
	return r.boardNotifyRepo
}

func (r *Registry) ActorsRepo() *actorsRepo.Repository {
	if r.actorsRepo == nil {
		r.actorsRepo = actorsRepo.NewRepository(r.pb)
	}
	return r.actorsRepo
}

func (r *Registry) PlayerActionsRepo() *playerActionsRepo.Repository {
	if r.playerActionsRepo == nil {
		r.playerActionsRepo = playerActionsRepo.NewRepository(r.pb)
	}
	return r.playerActionsRepo
}

func (r *Registry) FilesystemPbRepo() *filesystemRepo.PocketBase {
	if r.filesystemPbRepo == nil {
		r.filesystemPbRepo = filesystemRepo.NewRepository(r.pb)
	}
	return r.filesystemPbRepo
}

func (r *Registry) Seasons() *seasons.Seasons {
	if r.seasons == nil {
		r.seasons = seasons.NewSeasons(r.SeasonsRepo())
	}
	return r.seasons
}

func (r *Registry) Settings() *settings.Settings {
	if r.settings == nil {
		r.settings = settings.NewSettings(r.SettingsRepo(), r.Seasons())
	}
	return r.settings
}

func (r *Registry) Worlds() *worldsService.Worlds {
	if r.worlds == nil {
		r.worlds = worldsService.NewWorlds(r.WorldsRepo(), r.Effects())
	}
	return r.worlds
}

func (r *Registry) WorldsView() *worldsView.Worlds {
	if r.worldsView == nil {
		r.worldsView = worldsView.NewWorlds(r.WorldsViewRepo())
	}
	return r.worldsView
}

func (r *Registry) Cells() *cellsService.Cells {
	if r.cells == nil {
		r.cells = cellsService.NewCells(r.CellsRepo(), r.ActivityFilters(), r.Activities())
	}
	return r.cells
}

func (r *Registry) CellsView() *cellsView.Cells {
	if r.cellsView == nil {
		r.cellsView = cellsView.NewCells(r.CellsViewRepo())
	}
	return r.cellsView
}

func (r *Registry) Actions() *actionsService.Actions {
	if r.actions == nil {
		r.actions = actionsService.NewActions(r.ActionsRepo(), r.Worlds(), r.Cells())
	}
	return r.actions
}

func (r *Registry) ActionsView() *actionsView.Actions {
	if r.actionsView == nil {
		r.actionsView = actionsView.NewActions(r.ActionsViewRepo())
	}
	return r.actionsView
}

func (r *Registry) PlayerProgress() *progressService.PlayerProgress {
	if r.progress == nil {
		r.progress = progressService.NewPlayerProgress(
			r.PlayerProgressRepo(),
			r.PlayerProgressNotify(),
			r.Worlds(),
			r.Settings(),
			r.Outboxes(),
		)
	}
	return r.progress
}

func (r *Registry) PlayerProgressNotify() *progressService.PlayerProgressNotify {
	if r.progressNotify == nil {
		r.progressNotify = progressService.NewPlayerProgressNotify(r.PlayerProgressNotifyRepo())
	}
	return r.progressNotify
}

func (r *Registry) PlayerProgressView() *progressView.PlayerProgress {
	if r.progressView == nil {
		r.progressView = progressView.NewPlayerProgress(r.PlayerProgressViewRepo())
	}
	return r.progressView
}

func (r *Registry) Players() *players.Players {
	if r.players == nil {
		r.players = players.NewPlayers(
			r.PlayersRepo(),
			r.Actions(),
			r.PlayerProgress(),
			r.PlayerStats(),
			r.PlayerActions(),
		)
	}
	return r.players
}

func (r *Registry) PlayerStats() *player_stats.PlayerStats {
	if r.playerStats == nil {
		r.playerStats = player_stats.NewPlayerStats(r.PlayerStatsRepo())
	}
	return r.playerStats
}

func (r *Registry) Effects() *effects.Effects {
	if r.effects == nil {
		r.effects = effects.NewEffects(r.logger, r.EffectsRepo(), r.InventoriesRepo())
	}
	return r.effects
}

func (r *Registry) Inventories() *inventories.Inventories {
	if r.inventories == nil {
		r.inventories = inventories.NewInventories(
			r.InventoriesRepo(),
			r.InventoriesNotify(),
			r.Effects(),
			r.ItemsRepo(),
			r.Players(),
			r.PlayerInfo(),
			r.PlayerEvents(),
			r.PlayerFactory(),
			r.EventsSubscriber(),
		)
	}
	return r.inventories
}

func (r *Registry) InventoriesNotify() *inventories.Notify {
	if r.inventoriesNotify == nil {
		r.inventoriesNotify = inventories.NewInventoriesNotify(r.InventoriesNotifyRepo())
	}
	return r.inventoriesNotify
}

func (r *Registry) Activities() *activities.Activities {
	if r.activities == nil {
		r.activities = activities.NewActivities(r.ActivitiesRepo())
	}
	return r.activities
}

func (r *Registry) ActivityFilters() *activity_filters.ActivityFilters {
	if r.activityFilters == nil {
		r.activityFilters = activity_filters.NewActivityFilters(r.ActivityFiltersRepo())
	}
	return r.activityFilters
}

func (r *Registry) Items() *itemsService.Items {
	if r.items == nil {
		r.items = itemsService.NewItems(r.ItemsRepo())
	}
	return r.items
}

func (r *Registry) ItemsView() *itemsView.Items {
	if r.itemsView == nil {
		r.itemsView = itemsView.NewItems(r.ItemsViewRepo())
	}
	return r.itemsView
}

func (r *Registry) Board() *board.Board {
	if r.board == nil {
		r.board = board.NewBoard(r.Cells(), r.Worlds())
	}
	return r.board
}

func (r *Registry) BoardNotify() *board.Notify {
	if r.boardNotify == nil {
		r.boardNotify = board.NewBoardNotify(r.BoardNotifyRepo())
	}
	return r.boardNotify
}

func (r *Registry) Genres() *genresservice.Genres {
	if r.genres == nil {
		r.genres = genresservice.NewGenres(r.GenresRepo())
	}
	return r.genres
}

func (r *Registry) GenresView() *genresview.Genres {
	if r.genresView == nil {
		r.genresView = genresview.NewGenres(r.GenresViewRepo())
	}
	return r.genresView
}

func (r *Registry) Reviews() *reviews.Reviews {
	if r.reviews == nil {
		r.reviews = reviews.NewReviews("", r.ReviewsRepo(), r.ReviewsFiles())
	}
	return r.reviews
}

func (r *Registry) ReviewsFiles() *reviews_files.ReviewsFiles {
	if r.reviewsFiles == nil {
		r.reviewsFiles = reviews_files.NewReviewsFiles(r.ReviewsFilesRepo())
	}
	return r.reviewsFiles
}

func (r *Registry) Outboxes() *outboxes.Outboxes {
	if r.outboxes == nil {
		r.outboxes = outboxes.NewOutboxes(r.logger, r.OutboxesRepo())
	}
	return r.outboxes
}

func (r *Registry) EventStats() *event_stats.EventStats {
	if r.eventStats == nil {
		r.eventStats = event_stats.NewEventStats(r.EventStatsCachedRepo())
	}
	return r.eventStats
}

func (r *Registry) StreamTracker() *stream_tracker.StreamTracker {
	if r.streamTracker == nil {
		r.streamTracker = stream_tracker.NewStreamTracker(
			r.logger,
			r.StreamTrackerRepo(),
			r.PlayerInfo(),
		)
	}
	return r.streamTracker
}

func (r *Registry) Platforms() *platforms.Platforms {
	if r.platforms == nil {
		r.platforms = platforms.NewPlatforms(r.PlatformsRepo())
	}
	return r.platforms
}

func (r *Registry) Companies() *companies.Companies {
	if r.companies == nil {
		r.companies = companies.NewCompanies(r.CompaniesRepo())
	}
	return r.companies
}

func (r *Registry) Tags() *tags.Tags {
	if r.tags == nil {
		r.tags = tags.NewTags(r.TagsRepo())
	}
	return r.tags
}

func (r *Registry) Themes() *themes.Themes {
	if r.themes == nil {
		r.themes = themes.NewThemes(r.ThemesRepo())
	}
	return r.themes
}

func (r *Registry) GameTypes() *game_types.GameTypes {
	if r.gameTypes == nil {
		r.gameTypes = game_types.NewGameTypes(r.GameTypesRepo())
	}
	return r.gameTypes
}

func (r *Registry) HLTB() *how_long_to_beat.HowLongToBeat {
	if r.hltb == nil {
		r.hltb = how_long_to_beat.NewHowLongToBeat(r.HltbRepo(), r.HltbRemoteRepo())
	}
	return r.hltb
}

func (r *Registry) SteamSpy() *steam_spy.SteamSpy {
	if r.steamSpy == nil {
		r.steamSpy = steam_spy.NewSteamSpy(r.logger, r.SteamSpyRepo(), r.SteamSpyRemoteRepo())
	}
	return r.steamSpy
}

func (r *Registry) CheapShark() *cheapshark.CheapShark {
	if r.cheapShark == nil {
		r.cheapShark = cheapshark.NewCheapShark(r.CheapSharkRepo(), r.CheapSharkRemoteRepo())
	}
	return r.cheapShark
}

func (r *Registry) Github() *github.Github {
	if r.github == nil {
		r.github = github.NewGithub(r.GithubRepo())
	}
	return r.github
}

func (r *Registry) IGDB() *igdb.IGDB {
	if r.igdb == nil {
		r.igdb = igdb.NewIGDB(
			r.IGDBRepo(),
			r.IGDBRemoteRepo(),
			r.Activities(),
			r.Platforms(),
			r.Companies(),
			r.Tags(),
			r.Themes(),
			r.Genres(),
			r.GameTypes(),
			r.HLTB(),
			r.SteamSpy(),
			r.CheapShark(),
			r.Settings(),
		)
	}
	return r.igdb
}

func (r *Registry) ActionEvents() *action_events.ActionEvents {
	if r.actionEvents == nil {
		r.actionEvents = action_events.NewActionEvents()
	}
	return r.actionEvents
}

func (r *Registry) NPCs() *npcs.NPCs {
	if r.npc == nil {
		r.npc = npcs.NewNPCs(
			r.PlayersLocker(),
			r.NPCsRepo(),
			r.NPCsNotify(),
			r.Behaviors(),
			r.Effects(),
			r.ActionEvents(),
			r.Players(),
			r.Settings(),
			r.Seasons(),
		)
	}
	return r.npc
}

func (r *Registry) NPCsNotify() *npcs.Notify {
	if r.npcNotify == nil {
		r.npcNotify = npcs.NewNPCsNotify(r.NPCsNotifyRepo())
	}
	return r.npcNotify
}

func (r *Registry) CompletedActivities() *completed_activities.Query {
	if r.completedActivities == nil {
		r.completedActivities = completed_activities.NewQuery(r.CompletedActivitiesRepo())
	}
	return r.completedActivities
}

func (r *Registry) DoneResultCalculator() *activities.DoneResultCalculator {
	if r.doneResultCalculator == nil {
		r.doneResultCalculator = activities.NewDoneResultCalculator()
	}
	return r.doneResultCalculator
}

func (r *Registry) DropResultCalculator() *activities.DropResultCalculator {
	if r.dropResultCalculator == nil {
		r.dropResultCalculator = activities.NewDropResultCalculator()
	}
	return r.dropResultCalculator
}

func (r *Registry) PlayerEvents() *player_events.PlayerEvents {
	if r.playerEvents == nil {
		r.playerEvents = player_events.NewPlayerEvents(r.PlayerEventsRepo())
	}
	return r.playerEvents
}

func (r *Registry) PlayerInfo() *player_info.PlayerInfo {
	if r.playerInfo == nil {
		r.playerInfo = player_info.NewPlayerInfo(r.PlayerInfoRepo())
	}
	return r.playerInfo
}

func (r *Registry) EventsSubscriber() *scope.EventsSubscriber {
	if r.eventsSubscriber == nil {
		r.eventsSubscriber = scope.NewEventsSubscriber(r.Effects(), r.NPCs(), r.Worlds())
	}
	return r.eventsSubscriber
}

func (r *Registry) PlayerFactory() *player.Factory {
	if r.playerFactory == nil {
		r.playerFactory = player.NewFactory(r.Actions(), r.BoardNotify())
	}
	return r.playerFactory
}

func (r *Registry) NPCFactory() *npc.Factory {
	if r.npcFactory == nil {
		r.npcFactory = npc.NewFactory(r.BoardNotify())
	}
	return r.npcFactory
}

func (r *Registry) Actors() *actors.Actors {
	if r.actors == nil {
		r.actors = actors.NewActors(r.ActorsRepo())
	}
	return r.actors
}

func (r *Registry) Behaviors() *behaviors.Behaviors {
	if r.behaviors == nil {
		r.behaviors = behaviors.NewBehaviors(r.NPCFactory())
	}
	return r.behaviors
}

func (r *Registry) PlayerActions() *player_actions.PlayerActions {
	if r.playerActions == nil {
		r.playerActions = player_actions.NewPlayerActions(
			r.PlayerActionsRepo(),
			r.Settings(),
			r.Actions(),
		)
	}
	return r.playerActions
}

func (r *Registry) Filesystem() *filesystem.Filesystem {
	if r.filesystem == nil {
		r.filesystem = filesystem.NewFilesystem(r.FilesystemPbRepo())
	}
	return r.filesystem
}

func (r *Registry) WebP() *webp.WebP {
	if r.webp == nil {
		r.webp = webp.NewWebP(r.Filesystem())
	}
	return r.webp
}
