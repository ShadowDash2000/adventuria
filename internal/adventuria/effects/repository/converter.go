package repository

import (
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/schema"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

func RecordToEffect(record *core.Record) *model.EffectInfo {
	return model.RestoreEffectInfo(model.EffectData{
		Id:      record.Id,
		Name:    record.GetString(schema.EffectSchema.Name),
		Type:    model.EffectType(record.GetString(schema.EffectSchema.Type)),
		Payload: record.Get(schema.EffectSchema.Payload).(types.JSONRaw),
	})
}

func RecordsToEffects(records []*core.Record) []*model.EffectInfo {
	effects := make([]*model.EffectInfo, len(records))
	for i, record := range records {
		effects[i] = RecordToEffect(record)
	}
	return effects
}
