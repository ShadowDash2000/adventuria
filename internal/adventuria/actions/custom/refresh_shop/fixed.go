package refresh_shop

import (
	"adventuria/internal/adventuria/player_actions/custom/shop"
)

func (r *RefreshShop) doFixedRefresh(shop *shop.Shop) error {
	return shop.RefreshByFilterIDs()
}
