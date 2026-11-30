package go_to_jail

type UseType string

const (
	UseTypeAfterItemAdd UseType = "after_item_add"
	UseTypeAfterItemUse UseType = "after_item_use"
)

func (u UseType) IsValid() bool {
	switch u {
	case UseTypeAfterItemAdd, UseTypeAfterItemUse:
		return true
	default:
		return false
	}
}
