package repository

import (
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/schema"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

func RecordToCell(record *core.Record) *model.CellInfo {
	return model.RestoreCellInfo(model.CellData{
		Id:                       record.Id,
		Disabled:                 record.GetBool(schema.CellSchema.Disabled),
		Sort:                     record.GetInt(schema.CellSchema.Sort),
		Type:                     model.CellType(record.GetString(schema.CellSchema.Type)),
		World:                    record.GetString(schema.CellSchema.World),
		Filter:                   record.GetString(schema.CellSchema.Filter),
		AudioPreset:              record.GetString(schema.CellSchema.AudioPreset),
		Icon:                     record.GetString(schema.CellSchema.Icon),
		Name:                     record.GetString(schema.CellSchema.Name),
		Points:                   record.GetInt(schema.CellSchema.Points),
		DoneEnergyConsume:        record.GetInt(schema.CellSchema.DoneEnergyConsume),
		DropEnergyConsume:        record.GetInt(schema.CellSchema.DropEnergyConsume),
		Coins:                    record.GetInt(schema.CellSchema.Coins),
		Description:              record.GetString(schema.CellSchema.Description),
		Color:                    record.GetString(schema.CellSchema.Color),
		AverageCampaignTime:      record.GetFloat(schema.CellSchema.AverageCampaignTime),
		CantDrop:                 record.GetBool(schema.CellSchema.CantDrop),
		CantReroll:               record.GetBool(schema.CellSchema.CantReroll),
		IsSafeDrop:               record.GetBool(schema.CellSchema.IsSafeDrop),
		IsCustomFilterNotAllowed: record.GetBool(schema.CellSchema.IsCustomFilterNotAllowed),
		IsChangeGameNotAllowed:   record.GetBool(schema.CellSchema.IsChangeGameNotAllowed),
		DontGiveItemWheel:        record.GetBool(schema.CellSchema.DontGiveItemWheel),
		Payload:                  record.Get(schema.CellSchema.Payload).(types.JSONRaw),
		LocalOrder:               record.GetInt("local_order"),
		GlobalOrder:              record.GetInt("global_order"),
	})
}

func cellRowToCellInfo(dto *cellRow) *model.CellInfo {
	return model.RestoreCellInfo(model.CellData{
		Id:                       dto.Id,
		Disabled:                 dto.Disabled,
		Sort:                     dto.Sort,
		Type:                     model.CellType(dto.Type),
		World:                    dto.World,
		Filter:                   dto.Filter,
		AudioPreset:              dto.AudioPreset,
		Icon:                     dto.Icon,
		Name:                     dto.Name,
		Points:                   dto.Points,
		DoneEnergyConsume:        dto.DoneEnergyConsume,
		DropEnergyConsume:        dto.DropEnergyConsume,
		Coins:                    dto.Coins,
		Description:              dto.Description,
		Color:                    dto.Color,
		AverageCampaignTime:      dto.AverageCampaignTime,
		CantDrop:                 dto.CantDrop,
		CantReroll:               dto.CantReroll,
		IsSafeDrop:               dto.IsSafeDrop,
		IsCustomFilterNotAllowed: dto.IsCustomFilterNotAllowed,
		IsChangeGameNotAllowed:   dto.IsChangeGameNotAllowed,
		DontGiveItemWheel:        dto.DontGiveItemWheel,
		Payload:                  dto.Payload,
		LocalOrder:               dto.LocalOrder,
		GlobalOrder:              dto.GlobalOrder,
	})
}

func cellRowsToCellInfos(cellRows []cellRow) []*model.CellInfo {
	cells := make([]*model.CellInfo, len(cellRows))
	for i := range cellRows {
		cells[i] = cellRowToCellInfo(&cellRows[i])
	}
	return cells
}
