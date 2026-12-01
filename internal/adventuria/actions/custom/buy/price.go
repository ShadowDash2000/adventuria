package buy

import (
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_actions/custom/shop"
	"context"
)

func calculatePrice(
	ctx context.Context,
	playerEvents *events.Events,
	price int,
	shop *shop.Shop,
	mode model.EffectRunMode,
) (*events.BuyResult, error) {
	price = shop.ApplyPriceMultiplier(price)

	onItemBuy := &events.OnItemBuyEvent{
		Mode:   mode,
		Result: events.NewBuyResult(price),
	}
	err := playerEvents.OnItemBuy().Trigger(ctx, onItemBuy)
	if err != nil {
		return nil, err
	}

	return onItemBuy.Result, nil
}
