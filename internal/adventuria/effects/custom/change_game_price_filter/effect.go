package change_game_price_filter

import (
	"adventuria/internal/adventuria/actions"
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"context"
)

type actionsService interface {
	CanDo(ctx context.Context, actor *player.Actor, t model.ActionType) bool
}

type activities interface {
	GetRandomIDsByFilter(ctx context.Context, filter model.ActivityFilter) ([]string, error)
}

var _ effects.Effect = (*ChangeGamePriceFilter)(nil)

const Type model.EffectType = "change_game_price_filter"

type ChangeGamePriceFilter struct {
	effects.EffectBase
	payload    Payload
	actions    actionsService
	activities activities
}

func NewDef(actions actionsService, activities activities) effects.EffectDef {
	return effects.NewEffectDef(
		Type,
		func(effect *model.EffectInfo) (effects.Effect, error) {
			return New(actions, activities, effect)
		},
	)
}

func New(actions actionsService, activities activities, info *model.EffectInfo) (*ChangeGamePriceFilter, error) {
	payload, err := NewPayloadFromJSON(info.Payload())
	if err != nil {
		return nil, err
	}

	return &ChangeGamePriceFilter{
		EffectBase: effects.NewEffectBase(info),
		payload:    payload,
		actions:    actions,
		activities: activities,
	}, nil
}

func (c *ChangeGamePriceFilter) CanUse(ctx context.Context, actor *player.Actor) bool {
	if !c.actions.CanDo(ctx, actor, actions.ActionTypeRollWheel) {
		return false
	}

	state := actor.Player().LastAction().State()
	if state.ActivityCompletion == nil || state.ActivityFilter == nil {
		return false
	}

	if !state.ActivityCompletion.IsCustomFilterAllowed {
		return false
	}

	if state.ActivityFilter.Type != model.ActivityTypeGame {
		return false
	}

	if len(state.ActivityFilter.Activities) > 0 {
		return false
	}

	return true
}

func (c *ChangeGamePriceFilter) Subscribe(
	_ context.Context,
	actor *player.Actor,
	effectCtx effects.Context,
	callback effects.Callback,
) ([]event.Unsubscribe, error) {
	switch c.payload.UseType {
	case UseTypeUsable:
		return []event.Unsubscribe{
			actor.Events().OnAfterItemUse(effectCtx.InvItemID).BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterItemUseEvent) error {
				err := c.tryToApplyEffect(ctx, actor.Player())
				if err != nil {
					return err
				}

				callback(ctx)

				return e.Next()
			}, effectCtx.Priority),
		}, nil
	case UseTypeUnusable:
		return []event.Unsubscribe{
			actor.Events().OnAfterApplyMovement().BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterApplyMovementEvent) error {
				if !c.CanUse(ctx, actor) {
					return e.Next()
				}

				err := c.tryToApplyEffect(ctx, actor.Player())
				if err != nil {
					return err
				}

				callback(ctx)

				return e.Next()
			}, effectCtx.Priority),
			actor.Events().OnAfterItemAdd().BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterItemAddEvent) error {
				if e.Item.Inventory().ID() != effectCtx.InvItemID {
					return e.Next()
				}

				if !c.CanUse(ctx, actor) {
					return e.Next()
				}

				err := c.tryToApplyEffect(ctx, actor.Player())
				if err != nil {
					return err
				}

				callback(ctx)

				return e.Next()
			}, effectCtx.Priority),
		}, nil
	}
	return nil, nil
}

func (c *ChangeGamePriceFilter) tryToApplyEffect(ctx context.Context, player *model.Player) error {
	actionState := player.LastAction().State()
	if actionState.ActivityFilter == nil {
		return errs.ErrNoActiveActivityFilter
	}

	if c.payload.PriceType == PriceTypeMin {
		actionState.ActivityFilter.MinPrice = c.payload.Price
		actionState.ActivityFilter.MaxPrice = -1
	} else if c.payload.PriceType == PriceTypeMax {
		actionState.ActivityFilter.MinPrice = -1
		actionState.ActivityFilter.MaxPrice = c.payload.Price
	}

	ids, err := c.activities.GetRandomIDsByFilter(ctx, *actionState.ActivityFilter)
	if err != nil {
		return err
	}

	if len(ids) == 0 {
		return errs.ErrInvalidActivityFilter
	}

	actionState.Activities = &model.ActionActivitiesState{
		Ids: ids,
	}

	return nil
}
