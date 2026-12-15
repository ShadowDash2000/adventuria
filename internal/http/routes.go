package http

import (
	"adventuria/internal/adventuria"
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/http/actions"
	"adventuria/internal/http/cells"
	"adventuria/internal/http/completed_activities"
	"adventuria/internal/http/debug"
	"adventuria/internal/http/event_stats"
	"adventuria/internal/http/game_state"
	"adventuria/internal/http/genres"
	"adventuria/internal/http/inventory"
	"adventuria/internal/http/items"
	"adventuria/internal/http/leaderboard"
	"adventuria/internal/http/response"
	"adventuria/internal/http/update_review"
	"adventuria/pkg/ctxlanguage"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
)

func Route(game *adventuria.Game, registry *adventuria.Registry, router *router.Router[*core.RequestEvent]) {
	handlers := New(game, registry.Settings())
	completedActivitiesHandler := completed_activities.NewHandler(registry.CompletedActivities())
	eventStatsHandler := event_stats.NewHandler(registry.EventStats())
	updateReviewHandler := update_review.NewHandler(registry.Reviews())
	gameStateHandler := game_state.NewHandler(
		registry.Settings(),
		registry.PlayerInfo(),
		registry.PlayerProgress(),
		registry.Actors(),
		registry.NPCs(),
	)
	debugHandler := debug.NewHandler(game)
	inventoryHandler := inventory.NewHandler(registry.Settings(), registry.Inventories())
	cellsHandler := cells.NewHandler(registry.CellsView(), registry.WorldsView())
	leaderboardHandler := leaderboard.NewHandler(registry.PlayerProgressView())
	actionsHandler := actions.NewHandler(registry.ActionsView())
	genresHandler := genres.NewHandler(registry.GenresView())
	itemsHandler := items.NewHandler(registry.ItemsView())

	g := router.Group("/api")
	g.BindFunc(func(e *core.RequestEvent) error {
		e.Request = e.Request.WithContext(
			ctxlanguage.SetCtxLang(
				e.Request.Context(),
				resolveLanguage(e.Request.Header.Get("Accept-Language")),
			),
		)

		return e.Next()
	})

	g.GET("/event-stats", eventStatsHandler.EventStats)
	g.GET("/current-season", handlers.CurrentSeason)
	g.GET("/event-ended", handlers.IsEventEnded)
	g.GET("/completed-activities", completedActivitiesHandler.GetCompletedActivitiesByCellID)
	g.GET("/game-state", gameStateHandler.GetGameState)
	g.GET("/active-actors-list", gameStateHandler.GetActiveActorsList)
	g.GET("/active-actors", gameStateHandler.GetActiveActors)
	g.GET("/inventory", inventoryHandler.GetInventoryByPlayerID)
	g.GET("/cell", cellsHandler.GetDetailedByID)
	g.GET("/cells-board", cellsHandler.GetAllBoard)
	g.GET("/leaderboard", leaderboardHandler.GetLeaderboard)
	g.GET("/actions", actionsHandler.GetActions)
	g.GET("/genres", genresHandler.GetAllByName)
	g.GET("/glossary", itemsHandler.GetGlossary)
	g.GET("/item/{id}", itemsHandler.GetByID)

	ga := g.Group("")
	ga.Bind(apis.RequireAuth())

	gab := ga.Group("")
	gab.BindFunc(func(e *core.RequestEvent) error {
		err := game.IsActionsBlocked(e.Request.Context())
		if err != nil {
			return response.Error(e, err)
		}

		isDisabled, err := registry.PlayerInfo().IsDisabled(e.Request.Context(), e.Auth.Id)
		if err != nil {
			return response.Error(e, err)
		}
		if isDisabled {
			return response.Error(e, errs.ErrPlayerIsDisabled)
		}

		return e.Next()
	})

	gab.POST("/start", handlers.StartHandler)

	gab.POST("/roll", handlers.RollHandler)

	gab.POST("/update-review", updateReviewHandler.UpdateReviewByActionID)
	gab.GET("/available-actions", handlers.GetAvailableActions)
	gab.GET("/action-view", handlers.GetActionView)

	gab.POST("/reroll", handlers.RerollHandler)
	gab.POST("/drop", handlers.DropHandler)
	gab.POST("/done", handlers.DoneHandler)

	gab.POST("/generate-wheel", handlers.GenerateWheelHandler)
	gab.POST("/roll-wheel", handlers.RollWheelHandler)
	gab.POST("/roll-item", handlers.RollItemHandler)
	gab.POST("/roll-item-on-cell", handlers.RollItemOnCellHandler)

	gab.POST("/buy-item", handlers.BuyItemHandler)
	gab.POST("/refresh-shop", handlers.RefreshShopHandler)
	gab.POST("/coins-for-item", handlers.CoinsForItemHandler)
	gab.POST("/refill-energy-partial", handlers.RefillEnergyPartialHandler)
	gab.POST("/refill-energy-full", handlers.RefillEnergyFullHandler)

	gab.POST("/use-item", handlers.UseItemHandler)
	gab.POST("/drop-item", handlers.DropItemHandler)
	gab.GET("/effect-view", handlers.GetEffectView)

	debugGroup := gab.Group("/debug")
	debugGroup.BindFunc(func(e *core.RequestEvent) error {
		enabled, err := registry.PlayerInfo().IsDebugEnabled(e.Request.Context(), e.Auth.Id)
		if err != nil {
			return response.Error(e, err)
		}
		if !enabled {
			return response.Error(e, errs.ErrPlayerNotInDebugMode)
		}

		return e.Next()
	})

	debugGroup.POST("/move-to-cell-id", debugHandler.MoveToCellID)
	debugGroup.POST("/add-item", debugHandler.AddItemByID)
}
