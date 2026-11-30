package change_game_price_filter

type PriceType string

const (
	PriceTypeMin PriceType = "min"
	PriceTypeMax PriceType = "max"
)

func (p PriceType) IsValid() bool {
	switch p {
	case PriceTypeMin, PriceTypeMax:
		return true
	default:
		return false
	}
}
