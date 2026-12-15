package itemsview

import "adventuria/internal/adventuria/model"

type Filter struct {
	ExcludedItemTypes []model.ItemType
	Disabled          *bool
}
