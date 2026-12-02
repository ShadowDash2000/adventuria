package change_activity_by_id

import (
	"adventuria/internal/adventuria/actions"
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_events/custom/activity_changed"
	"adventuria/pkg/event"
	"context"
)

type actionsService interface {
	CanDo(ctx context.Context, actor *player.Actor, t model.ActionType) bool
}

type activities interface {
	GetByID(ctx context.Context, id string) (*model.Activity, error)
	GetByIDs(ctx context.Context, ids []string) ([]*model.Activity, error)
}

type playerEvents interface {
	Save(ctx context.Context, playerEvent *model.PlayerEventInfo) (*model.PlayerEventInfo, error)
}

var _ effects.Effect = (*ChangeActivityById)(nil)

const Type model.EffectType = "change_activity_by_id"

type ChangeActivityById struct {
	effects.EffectBase
	payload      Payload
	actions      actionsService
	activities   activities
	playerEvents playerEvents
}

func NewDef(actions actionsService, activities activities, playerEvents playerEvents) effects.EffectDef {
	return effects.NewEffectDef(
		Type,
		func(effect *model.EffectInfo) (effects.Effect, error) {
			return New(actions, activities, playerEvents, effect)
		},
	)
}

func New(actions actionsService, activities activities, playerEvents playerEvents, info *model.EffectInfo) (*ChangeActivityById, error) {
	payload, err := NewPayloadFromJSON(info.Payload())
	if err != nil {
		return nil, err
	}

	return &ChangeActivityById{
		EffectBase:   effects.NewEffectBase(info),
		payload:      payload,
		actions:      actions,
		activities:   activities,
		playerEvents: playerEvents,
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
			lasAction := actor.Player().LastAction()
			previousActivityId := lasAction.Activity()

			previousActivity, newActivity, err := activity_changed.GetActivities(ctx, c.activities, previousActivityId, c.payload.ActivityId)
			if err != nil {
				return err
			}

			lasAction.SetActivity(c.payload.ActivityId)

			_, err = activity_changed.RecordActivityChange(ctx, c.playerEvents, actor.Player(), previousActivity, newActivity)
			if err != nil {
				return err
			}

			callback(ctx)

			return e.Next()
		}, effectCtx.Priority),
		actor.Events().OnAfterApplyMovement().BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterApplyMovementEvent) error {
			callback(ctx)

			return e.Next()
		}, effectCtx.Priority),
	}, nil
}
