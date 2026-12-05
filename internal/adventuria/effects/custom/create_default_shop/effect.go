package create_default_shop

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_actions/custom/shop"
	"adventuria/pkg/event"
	"context"
)

type itemsService interface {
	GetAllBuyableIDsByType(ctx context.Context, t model.ItemType) ([]string, error)
}

type playerActions interface {
	Save(ctx context.Context, action *model.PlayerActionInfo) (*model.PlayerActionInfo, error)
}

var _ effects.Effect = (*CreateDefaultShop)(nil)

const Type model.EffectType = "create_default_shop"

type CreateDefaultShop struct {
	effects.EffectBase
	payload       Payload
	items         itemsService
	playerActions playerActions
}

func NewDef(items itemsService, playerActions playerActions) effects.EffectDef {
	return effects.NewEffectDef(
		Type,
		func(effect *model.EffectInfo) (effects.Effect, error) {
			return New(items, playerActions, effect)
		},
	)
}

func New(items itemsService, playerActions playerActions, info *model.EffectInfo) (*CreateDefaultShop, error) {
	payload, err := NewPayloadFromJSON(info.Payload())
	if err != nil {
		return nil, err
	}

	return &CreateDefaultShop{
		EffectBase:    effects.NewEffectBase(info),
		payload:       payload,
		items:         items,
		playerActions: playerActions,
	}, nil
}

func (c *CreateDefaultShop) CanUse(_ context.Context, actor *player.Actor) bool {
	return !actor.Player().Actions().Has[*shop.Shop](shop.PlayerActionType)
}

func (c *CreateDefaultShop) Subscribe(
	_ context.Context,
	actor *player.Actor,
	effectCtx effects.Context,
	callback effects.Callback,
) ([]event.Unsubscribe, error) {
	return []event.Unsubscribe{
		actor.Events().OnAfterItemUse(effectCtx.InvItemID).BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterItemUseEvent) error {
			ids, err := c.items.GetAllBuyableIDsByType(ctx, c.payload.ItemType)
			if err != nil {
				return err
			}

			shopAction, err := shop.New(shop.Payload{
				Type:            shop.TypeDefault,
				Theme:           c.payload.Theme,
				PriceMultiplier: c.payload.PriceMultiplier,
				RefreshPrice:    c.payload.RefreshPrice,
				MaxItems:        c.payload.MaxItems,
				Filter: shop.Filter{
					ItemType: c.payload.ItemType,
				},
			})
			if err != nil {
				return err
			}

			err = shopAction.Refresh(ids)
			if err != nil {
				return err
			}

			action, err := model.NewPlayerAction(model.PlayerActionCreate{
				PlayerId:     actor.Player().ID(),
				ActionId:     actor.Player().LastAction().ActionChainID(),
				PlayerAction: shopAction,
			})
			if err != nil {
				return err
			}

			_, err = c.playerActions.Save(ctx, action)
			if err != nil {
				return err
			}

			callback(ctx)

			return e.Next()
		}, effectCtx.Priority),
	}, nil
}
