package leaderboard

import (
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/player_progress/service/view"
	"adventuria/internal/http/response"
	"context"
	"net/http"
	"strconv"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type playerProgressService interface {
	GetLeaderboard(ctx context.Context, seasonId string, limit int64) ([]*view.PlayerLeaderboard, error)
}

type Handler struct {
	playerProgress playerProgressService
}

func NewHandler(playerProgress playerProgressService) *Handler {
	return &Handler{
		playerProgress: playerProgress,
	}
}

func (h *Handler) GetLeaderboard(e *core.RequestEvent) error {
	seasonId := e.Request.URL.Query().Get("seasonId")
	limitRaw := e.Request.URL.Query().Get("limit")

	var (
		err   error
		limit int64 = -1
	)
	if limitRaw != "" {
		limit, err = strconv.ParseInt(limitRaw, 10, 64)
		if err != nil {
			return response.Error(e, &errs.AppError{
				Code:    "invalid_limit",
				Message: "Invalid limit value",
				Status:  http.StatusBadRequest,
			})
		}

		if limit <= 0 {
			limit = -1
		}
	}

	players, err := h.playerProgress.GetLeaderboard(e.Request.Context(), seasonId, limit)
	if err != nil {
		return response.Error(e, err)
	}

	return response.Success(e, playersLeaderboardToView(players))
}
