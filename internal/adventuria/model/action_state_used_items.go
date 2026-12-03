package model

import "slices"

type ActionUsedItemsState []ActionUsedItemState

func (a *ActionUsedItemsState) Clone() ActionUsedItemsState {
	if a == nil {
		return nil
	}

	return slices.Clone(*a)
}

func (a *ActionUsedItemsState) Add(item ActionUsedItemState) {
	*a = append(*a, item)
}

type ActionUsedItemState struct {
	Id string
}
