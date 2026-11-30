package change_game_price_filter

type UseType string

const (
	UseTypeUsable   UseType = "usable"
	UseTypeUnusable UseType = "unusable"
)

func (u UseType) IsValid() bool {
	switch u {
	case UseTypeUsable, UseTypeUnusable:
		return true
	default:
		return false
	}
}
