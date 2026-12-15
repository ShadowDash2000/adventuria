package itemsrepository

import (
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/schema"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func RecordToItem(record *core.Record) *model.Item {
	return model.RestoreItem(model.ItemData{
		Id:                record.Id,
		Disabled:          record.GetBool(schema.ItemSchema.Disabled),
		Name:              record.GetString(schema.ItemSchema.Name),
		Slug:              record.GetString(schema.ItemSchema.Slug),
		Icon:              record.GetString(schema.ItemSchema.Icon),
		Effects:           record.GetStringSlice(schema.ItemSchema.Effects),
		DeleteTriggers:    sliceToDeleteTriggers(record.GetStringSlice(schema.ItemSchema.DeleteTriggers)),
		IsUsingSlot:       record.GetBool(schema.ItemSchema.IsUsingSlot),
		IsActiveByDefault: record.GetBool(schema.ItemSchema.IsActiveByDefault),
		CanDrop:           record.GetBool(schema.ItemSchema.CanDrop),
		IsRollable:        record.GetBool(schema.ItemSchema.IsRollable),
		Description:       record.GetString(schema.ItemSchema.Description),
		Type:              model.ItemType(record.GetString(schema.ItemSchema.Type)),
		Price:             record.GetInt(schema.ItemSchema.Price),
	})
}

func sliceToDeleteTriggers(s []string) []model.ItemDeleteTrigger {
	if len(s) == 0 {
		return nil
	}

	res := make([]model.ItemDeleteTrigger, len(s))
	for i, trigger := range s {
		res[i] = model.ItemDeleteTrigger(trigger)
	}
	return res
}

func RecordsToItems(records []*core.Record) []*model.Item {
	items := make([]*model.Item, len(records))
	for i, record := range records {
		items[i] = RecordToItem(record)
	}
	return items
}
