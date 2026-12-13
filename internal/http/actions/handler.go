package actions

import (
	"adventuria/internal/adventuria/actions/service/view"
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/http/response"
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type actionsService interface {
	GetActions(ctx context.Context, filter view.Filter, cursor *view.Cursor, limit int64) (*view.ActionsResult, error)
}

type Handler struct {
	actions actionsService
}

func NewHandler(actions actionsService) *Handler {
	return &Handler{
		actions: actions,
	}
}

func (h *Handler) GetActions(e *core.RequestEvent) error {
	limitRaw := e.Request.URL.Query().Get("limit")

	if limitRaw == "" {
		return response.Error(e, &errs.AppError{
			Code:    "invalid_limit",
			Message: "Invalid limit value",
			Status:  http.StatusBadRequest,
		})
	}

	limit, err := strconv.ParseInt(limitRaw, 10, 64)
	if err != nil {
		return response.Error(e, &errs.AppError{
			Code:    "invalid_limit",
			Message: "Invalid limit value",
			Status:  http.StatusBadRequest,
		})
	}

	if limit <= 0 {
		return response.Error(e, &errs.AppError{
			Code:    "invalid_limit",
			Message: "Invalid limit value",
			Status:  http.StatusBadRequest,
		})
	}

	filter := view.Filter{}

	actionPlayerId := e.Request.URL.Query().Get("action_player_id")
	if actionPlayerId != "" {
		filter.ActionPlayerId = &actionPlayerId
	}

	actionStatusesRaw := e.Request.URL.Query().Get("action_statuses")
	if actionStatusesRaw != "" {
		actionStatuses := strings.Split(actionStatusesRaw, ",")
		if len(actionStatuses) >= 100 {
			return response.Error(e, &errs.AppError{
				Code:    "too_many_action_statuses",
				Message: "Too many action statuses",
				Status:  http.StatusBadRequest,
			})
		}

		for _, actionStatus := range actionStatuses {
			filter.ActionStatuses = append(filter.ActionStatuses, model.ActionStatus(actionStatus))
		}
	}

	cellTypesRaw := e.Request.URL.Query().Get("cell_types")
	if cellTypesRaw != "" {
		cellTypes := strings.Split(cellTypesRaw, ",")
		if len(cellTypes) >= 100 {
			return response.Error(e, &errs.AppError{
				Code:    "too_many_cell_types",
				Message: "Too many cell types",
				Status:  http.StatusBadRequest,
			})
		}

		for _, cellType := range cellTypes {
			filter.CellTypes = append(filter.CellTypes, model.CellType(cellType))
		}
	}

	actionCreatedFromRaw := e.Request.URL.Query().Get("action_created_from")
	if actionCreatedFromRaw != "" {
		actionCreatedFrom, err := time.Parse(time.RFC3339, actionCreatedFromRaw)
		if err != nil {
			return response.Error(e, &errs.AppError{
				Code:    "invalid_action_created_from",
				Message: "Invalid action created from",
				Status:  http.StatusBadRequest,
			})
		}

		filter.ActionCreatedFrom = &actionCreatedFrom
	}

	actionCreatedToRaw := e.Request.URL.Query().Get("action_created_to")
	if actionCreatedToRaw != "" {
		actionCreatedTo, err := time.Parse(time.RFC3339, actionCreatedToRaw)
		if err != nil {
			return response.Error(e, &errs.AppError{
				Code:    "invalid_action_created_to",
				Message: "Invalid action created to",
				Status:  http.StatusBadRequest,
			})
		}

		filter.ActionCreatedTo = &actionCreatedTo
	}

	createdRow := e.Request.URL.Query().Get("cursor_created")
	id := e.Request.URL.Query().Get("cursor_id")

	var cursor *view.Cursor
	if createdRow != "" {
		if id == "" {
			return response.Error(e, &errs.AppError{
				Code:    "invalid_cursor",
				Message: "Invalid cursor",
				Status:  http.StatusBadRequest,
			})
		}

		created, err := time.Parse(time.RFC3339, createdRow)
		if err != nil {
			return response.Error(e, &errs.AppError{
				Code:    "invalid_cursor",
				Message: "Invalid cursor",
				Status:  http.StatusBadRequest,
			})
		}

		cursor = &view.Cursor{
			Created: created,
			Id:      id,
		}
	}

	res, err := h.actions.GetActions(e.Request.Context(), filter, cursor, limit)
	if err != nil {
		return response.Error(e, err)
	}

	return response.Success(e, actionsToResult(res))
}
