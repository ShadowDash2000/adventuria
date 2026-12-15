package items

import (
	"adventuria/internal/adventuria/items/service/view"
	"adventuria/internal/adventuria/model"
)

type itemView struct {
	Id          string         `json:"id"`
	Type        model.ItemType `json:"type"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Icon        string         `json:"icon"`
	Price       int            `json:"price"`
}

func itemToView(item *itemsview.Item) *itemView {
	return &itemView{
		Id:          item.Id,
		Type:        item.Type,
		Name:        item.Name,
		Description: item.Description,
		Icon:        item.Icon,
		Price:       item.Price,
	}
}

func itemsToView(items []*itemsview.Item) []*itemView {
	res := make([]*itemView, len(items))
	for i, item := range items {
		res[i] = itemToView(item)
	}
	return res
}
