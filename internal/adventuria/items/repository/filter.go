package itemsrepository

import (
	"adventuria/internal/adventuria/items"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbhelper"
	"fmt"

	"ganigeorgiev.com/pocketbase/dbx"
)

func buildQueryFromFilter(filter items.Filter, q *dbx.SelectQuery) {
	if len(filter.Ids) > 0 {
		q.AndWhere(dbx.In(
			schema.ItemSchema.Id,
			pbhelper.SliceToAny(filter.Ids)...,
		))
		return
	}

	if filter.ItemType != "" {
		q.AndWhere(dbx.HashExp{
			schema.ItemSchema.Type: filter.ItemType,
		})
	}

	if filter.Disabled != nil {
		q.AndWhere(dbx.HashExp{
			schema.ItemSchema.Disabled: *filter.Disabled,
		})
	}

	if filter.IsRollable != nil {
		q.AndWhere(dbx.HashExp{
			schema.ItemSchema.IsRollable: *filter.IsRollable,
		})
	}

	if filter.PriceGreaterThan != nil {
		q.AndWhere(dbx.NewExp(
			fmt.Sprintf("%s > {:price_greater_than}", schema.ItemSchema.Price),
			dbx.Params{"price_greater_than": *filter.PriceGreaterThan},
		))
	}
}
