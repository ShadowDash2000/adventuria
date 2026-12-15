package itemsviewrepository

import (
	"adventuria/internal/adventuria/items/service/view"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbhelper"

	"ganigeorgiev.com/pocketbase/dbx"
)

func buildQueryFromFilter(filter itemsview.Filter, q *dbx.SelectQuery) {
	if len(filter.ExcludedItemTypes) > 0 {
		q.AndWhere(dbx.NotIn(
			schema.ItemSchema.Type,
			pbhelper.SliceToAny(filter.ExcludedItemTypes)...,
		))
		return
	}

	if filter.Disabled != nil {
		q.AndWhere(dbx.HashExp{
			schema.ItemSchema.Disabled: *filter.Disabled,
		})
	}
}
