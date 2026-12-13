package errs

import (
	"fmt"
	"net/http"
)

type AppError struct {
	Code       string
	Message    string
	Status     int
	Translates map[string]string

	cause *AppError
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.cause
}

func (e *AppError) WithArgs(args ...any) *AppError {
	appErr := *e

	appErr.Message = fmt.Sprintf(e.Message, args...)

	appErr.Translates = make(map[string]string, len(e.Translates))
	for lang, message := range e.Translates {
		appErr.Translates[lang] = fmt.Sprintf(message, args...)
	}

	appErr.cause = e

	return &appErr
}

var (
	ErrSettingsNotFound = &AppError{
		Code:    "settings_not_found",
		Message: "Settings not found",
		Translates: map[string]string{
			"ru": "Настройки не найдены",
		},
	}
	ErrSeasonNotFound = &AppError{
		Code:    "season_not_found",
		Message: "Season not found",
	}
	ErrPlayerNotFound = &AppError{
		Code:    "player_not_found",
		Message: "Player not found",
	}
	ErrProgressNotFound = &AppError{
		Code:    "progress_not_found",
		Message: "Player progress not found",
	}
	ErrActionNotFound = &AppError{
		Code:    "action_not_found",
		Message: "Action not found",
	}
	ErrItemNotFound = &AppError{
		Code:    "item_not_found",
		Message: "Item not found",
	}
	ErrInventoryNotFound = &AppError{
		Code:    "inventory_not_found",
		Message: "Inventory not found",
	}
	ErrGenreNotFound = &AppError{
		Code:    "genre_not_found",
		Message: "Genre not found",
	}
	ErrPlatformNotFound = &AppError{
		Code:    "platform_not_found",
		Message: "Platform not found",
	}
	ErrActivityFilterNotFound = &AppError{
		Code:    "activity_filter_not_found",
		Message: "Activity filter not found",
	}
	ErrCellNotFound = &AppError{
		Code:    "cell_not_found",
		Message: "Cell not found",
	}
	ErrReviewNotFound = &AppError{
		Code:    "review_not_found",
		Message: "Review not found",
	}
	ErrOutboxNotFound = &AppError{
		Code:    "outbox_not_found",
		Message: "Outbox not found",
	}
	ErrEffectNotFound = &AppError{
		Code:    "effect_not_found",
		Message: "Effect not found",
	}
	ErrCheapSharkNotFound = &AppError{
		Code:    "cheapshark_not_found",
		Message: "Cheapshark not found",
	}
	ErrHowLongToBeatNotFound = &AppError{
		Code:    "howlongtobeat_not_found",
		Message: "HowLongToBeat not found",
	}
	ErrSteamSpyNotFound = &AppError{
		Code:    "steam_spy_not_found",
		Message: "Steam Spy not found",
	}
	ErrCompanyNotFound = &AppError{
		Code:    "company_not_found",
		Message: "Company not found",
	}
	ErrTagNotFound = &AppError{
		Code:    "tag_not_found",
		Message: "Tag not found",
	}
	ErrThemeNotFound = &AppError{
		Code:    "theme_not_found",
		Message: "Theme not found",
	}
	ErrGameTypeNotFound = &AppError{
		Code:    "game_type_not_found",
		Message: "Game type not found",
	}
	ErrActivityNotFound = &AppError{
		Code:    "activity_not_found",
		Message: "Activity not found",
	}
	ErrPlayerStatsNotFound = &AppError{
		Code:    "player_stats_not_found",
		Message: "Player stats not found",
	}
	ErrActionEventNotFound = &AppError{
		Code:    "action_event_not_found",
		Message: "Action event not found",
	}
	ErrNPCNotFound = &AppError{
		Code:    "npc_not_found",
		Message: "NPC not found",
	}
	ErrReviewFileNotFound = &AppError{
		Code:    "review_file_not_found",
		Message: "Review file not found",
	}
	ErrPlayerEventNotFound = &AppError{
		Code:    "player_event_not_found",
		Message: "Player event not found",
	}
	ErrPlayerTaskNotFound = &AppError{
		Code:    "player_task_not_found",
		Message: "Player task not found",
	}
	ErrPlayerActionNotFound = &AppError{
		Code:    "player_action_not_found",
		Message: "Player action not found",
	}

	ErrReviewCommentTooLong = &AppError{
		Code:    "review_comment_max_size",
		Message: "Review comment is too long",
		Status:  http.StatusBadRequest,
		Translates: map[string]string{
			"ru": "Комментарий к обзору слишком длинный",
		},
	}
	ErrReviewFileSizeTooBig = &AppError{
		Code:    "review_file_size_too_big",
		Message: "One of review files size is too big (> %d mb)",
		Status:  http.StatusBadRequest,
		Translates: map[string]string{
			"ru": "Размер одного из файлов в обзоре слишком большой (> %d мб)",
		},
	}
	ErrReviewTotalFilesSizeTooBig = &AppError{
		Code:    "review_total_files_size_too_big",
		Message: "Total files size in review is too big (> %d mb)",
		Status:  http.StatusBadRequest,
		Translates: map[string]string{
			"ru": "Общий размер файлов в обзоре слишком большой (> %d мб)",
		},
	}
	ErrReviewScoreInvalid = &AppError{
		Code:    "review_score_invalid",
		Message: "Invalid review score",
		Status:  http.StatusBadRequest,
		Translates: map[string]string{
			"ru": "Недопустимая оценка обзора",
		},
	}

	ErrNotEnoughMoney = &AppError{
		Code:    "not_enough_money",
		Message: "Not enough money",
		Status:  http.StatusBadRequest,
		Translates: map[string]string{
			"ru": "Недостаточно денег",
		},
	}
	ErrNotEnoughEnergy = &AppError{
		Code:    "not_enough_energy",
		Message: "Not enough energy",
		Status:  http.StatusBadRequest,
		Translates: map[string]string{
			"ru": "Недостаточно энергии",
		},
	}
	ErrNotEnoughInventorySlots = &AppError{
		Code:    "not_enough_inventory_slots",
		Message: "Not enough inventory slots",
		Status:  http.StatusBadRequest,
		Translates: map[string]string{
			"ru": "Недостаточно слотов в инвентаре",
		},
	}

	ErrUnknownAction = &AppError{
		Code:    "unknown_action",
		Message: "Unknown action",
		Status:  http.StatusBadRequest,
	}

	ErrUnknownCellType = &AppError{
		Code:    "unknown_cell_type",
		Message: "Unknown cell type",
	}
	ErrUnknownEffectType = &AppError{
		Code:    "unknown_effect_type",
		Message: "Unknown effect type",
	}
	ErrUnknownActionEventType = &AppError{
		Code:    "unknown_action_event_type",
		Message: "Unknown action event type",
	}
	ErrUnknownNPCBehaviorType = &AppError{
		Code:    "unknown_npc_behavior_type",
		Message: "Unknown NPC behavior type",
	}
	ErrUnknownDeleteTriggerType = &AppError{
		Code:    "unknown_delete_trigger_type",
		Message: "Unknown delete trigger type",
	}

	ErrNoPendingOutbox = &AppError{
		Code:    "no_pending_outbox",
		Message: "No pending outbox",
	}

	ErrPlayerIsBusy = &AppError{
		Code:    "player_is_busy",
		Message: "Player is busy",
		Status:  http.StatusConflict,
	}

	ErrDontDoThat = &AppError{
		Code:    "dont_do_that",
		Message: "Don't do that",
		Status:  http.StatusNotImplemented,
	}

	ErrNoActiveActivity = &AppError{
		Code:    "no_active_activity",
		Message: "No active activity",
	}
	ErrNoActiveActivityFilter = &AppError{
		Code:    "no_active_activity_filter",
		Message: "No active activity filter",
	}
	ErrNoActiveItems = &AppError{
		Code:    "no_active_items",
		Message: "No active items",
	}
	ErrNoActiveShop = &AppError{
		Code:    "no_active_shop",
		Message: "No active shop",
	}
	ErrNoActiveCoinsForItemDeal = &AppError{
		Code:    "no_active_coins_for_item_deal",
		Message: "No active coins for item deal",
	}
	ErrNoActiveEnergyRefill = &AppError{
		Code:    "no_active_energy_refill",
		Message: "No active energy refill",
	}

	ErrInvalidActivityFilter = &AppError{
		Code:    "invalid_activity_filter",
		Message: "Invalid activity filter",
	}

	ErrAllActionsBlocked = &AppError{
		Code:    "all_actions_blocked",
		Message: "All actions are blocked",
		Status:  http.StatusLocked,
	}
	ErrPlayerIsDisabled = &AppError{
		Code:    "player_is_disabled",
		Message: "Player is disabled",
	}
	ErrPlayerNotInDebugMode = &AppError{
		Code:    "player_not_in_debug_mode",
		Message: "Player not in debug mode",
	}
	ErrCellEventSchedulerRunning = &AppError{
		Code:    "cell_event_scheduler_running",
		Message: "Cell event scheduler is running",
		Status:  http.StatusLocked,
	}
	ErrCellEventSchedulerAlreadyRunning = &AppError{
		Code:    "cell_event_scheduler_already_running",
		Message: "Cell event scheduler is already running",
	}
	ErrCellIsDisabled = &AppError{
		Code:    "cell_is_disabled",
		Message: "Cell is disabled",
	}
	ErrSeasonEnded = &AppError{
		Code:    "season_ended",
		Message: "Season ended",
	}

	ErrNothingToUpdate = &AppError{
		Code:    "nothing_to_update",
		Message: "Nothing to update",
		Status:  http.StatusBadRequest,
	}

	ErrReachedEnergyLimit = &AppError{
		Code:    "reached_energy_limit",
		Message: "Reached energy limit",
		Translates: map[string]string{
			"ru": "Достигнут лимит энергии",
		},
	}
)
