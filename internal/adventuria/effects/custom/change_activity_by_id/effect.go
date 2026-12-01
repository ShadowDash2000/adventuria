package change_activity_by_id

import (
	"adventuria/internal/adventuria/actions"
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"context"
)

type actionsService interface {
	CanDo(ctx context.Context, actor *player.Actor, t model.ActionType) bool
}

type activities interface {
	GetByID(ctx context.Context, id string) (*model.Activity, error)
}

var _ effects.Effect = (*ChangeActivityById)(nil)

const Type model.EffectType = "change_activity_by_id"

type ChangeActivityById struct {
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

func New(actions actionsService, activities activities, info *model.EffectInfo) (*ChangeActivityById, error) {
	payload, err := NewPayloadFromJSON(info.Payload())
	if err != nil {
		return nil, err
	}

	return &ChangeActivityById{
		EffectBase: effects.NewEffectBase(info),
		payload:    payload,
		actions:    actions,
		activities: activities,
	}, nil
}

func (c *ChangeActivityById) CanUse(ctx context.Context, actor *player.Actor) bool {
	state := actor.Player().LastAction().State()
	if state.ActivityCompletion == nil {
		return false
	}

	if !state.ActivityCompletion.IsChangeActivityAllowed {
		return false
	}

	ok := c.actions.CanDo(ctx, actor, actions.ActionTypeDrop)
	if !ok {
		return false
	}

	ok = c.actions.CanDo(ctx, actor, actions.ActionTypeDone)
	if !ok {
		return false
	}

	return true
}

func (c *ChangeActivityById) Subscribe(
	_ context.Context,
	actor *player.Actor,
	effectCtx effects.Context,
	callback effects.Callback,
) ([]event.Unsubscribe, error) {
	return []event.Unsubscribe{
		actor.Events().OnAfterItemUse(effectCtx.InvItemID).BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterItemUseEvent) error {
			actor.Player().LastAction().SetActivity(c.payload.ActivityId)

			callback(ctx)

			return e.Next()
		}, effectCtx.Priority),
		actor.Events().OnAfterApplyMovement().BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterApplyMovementEvent) error {
			callback(ctx)

			return e.Next()
		}, effectCtx.Priority),
	}, nil
}
