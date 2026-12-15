package itemsview

import "adventuria/internal/adventuria/model"

type Item struct {
	Id          string
	Type        model.ItemType
	Name        string
	Description string
	Icon        string
	Price       int
}
