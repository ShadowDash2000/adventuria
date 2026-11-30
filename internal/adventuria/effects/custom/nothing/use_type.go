package nothing

type UseType string

const (
	UseTypeAfterItemAdd   UseType = "after_item_add"
	UseTypeAfterItemUse   UseType = "after_item_use"
	UseTypeBeforeGameDone UseType = "before_game_done"
)

func (u UseType) IsValid() bool {
	switch u {
	case UseTypeAfterItemAdd, UseTypeAfterItemUse, UseTypeBeforeGameDone:
		return true
	default:
		return false
	}
}
