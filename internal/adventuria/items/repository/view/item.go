package itemsviewrepository

import (
	itemView "adventuria/internal/adventuria/items/service/view"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbhelper"
)

type itemRow struct {
	Id          string         `db:"id"`
	Type        model.ItemType `db:"type"`
	Name        string         `db:"name"`
	Description string         `db:"description"`
	Icon        string         `db:"icon"`
	Price       int            `db:"price"`
}

func (i *itemRow) toItem() *itemView.Item {
	if i == nil {
		return nil
	}

	return &itemView.Item{
		Id:          i.Id,
		Type:        i.Type,
		Name:        i.Name,
		Description: i.Description,
		Icon:        pbhelper.BuildFilePath(schema.CollectionItems, i.Id, i.Icon),
		Price:       i.Price,
	}
}
