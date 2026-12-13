package view

import (
	"adventuria/internal/adventuria/actions/service/view"
	"adventuria/pkg/pbhelper"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

type filterColumns struct {
	ActionPlayerId string
	ActionStatus   string
	CellType       string
	ActionCreated  string
}

func buildQueryFromFilter(filter view.Filter, q *dbx.SelectQuery, columns filterColumns) {
	if filter.ActionPlayerId != nil {
		q.AndWhere(dbx.HashExp{
			columns.ActionPlayerId: *filter.ActionPlayerId,
		})
	}

	if filter.ActionCreatedFrom != nil {
		createdFrom, _ := types.ParseDateTime(*filter.ActionCreatedFrom)

		q.AndWhere(dbx.NewExp(columns.ActionCreated+" > {:filterCreatedFrom}", dbx.Params{
			"filterCreatedFrom": createdFrom,
		}))
	}

	if filter.ActionCreatedTo != nil {
		createdTo, _ := types.ParseDateTime(*filter.ActionCreatedTo)

		q.AndWhere(dbx.NewExp(columns.ActionCreated+" < {:filterCreatedTo}", dbx.Params{
			"filterCreatedTo": createdTo,
		}))
	}

	if len(filter.ActionStatuses) > 0 {
		q.AndWhere(dbx.In(
			columns.ActionStatus,
			pbhelper.SliceToAny(filter.ActionStatuses)...,
		))
	}

	if len(filter.CellTypes) > 0 {
		q.AndWhere(dbx.In(
			columns.CellType,
			pbhelper.SliceToAny(filter.CellTypes)...,
		))
	}
}
