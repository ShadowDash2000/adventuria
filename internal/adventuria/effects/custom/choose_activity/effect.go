package choose_activity

import (
	"adventuria/internal/adventuria/actions"
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_events/custom/activity_changed"
	"adventuria/pkg/event"
	"context"
	"errors"
	"slices"
)

type actionsService interface {
	CanDo(ctx context.Context, actor *player.Actor, t model.ActionType) bool
}

type activities interface {
	GetByIDs(ctx context.Context, ids []string) ([]*model.Activity, error)
}

type playerEvents interface {
	Save(ctx context.Context, playerEvent *model.PlayerEventInfo) (*model.PlayerEventInfo, error)
}

var _ effects.Effect = (*ChooseActivity)(nil)

const Type model.EffectType = "choose_activity"

type ChooseActivity struct {
	effects.EffectBase
	actions      actionsService
	activities   activities
	playerEvents playerEvents
}

func NewDef(actions actionsService, activities activities, playerEvents playerEvents) effects.EffectDef {
	return effects.NewEffectDef(
		Type,
		func(effect *model.EffectInfo) (effects.Effect, error) {
			return &ChooseActivity{
				EffectBase:   effects.NewEffectBase(effect),
				actions:      actions,
				activities:   activities,
				playerEvents: playerEvents,
			}, nil
		},
	)
}

func (c *ChooseActivity) CanUse(ctx context.Context, actor *player.Actor) bool {
	activitiesState := actor.Player().LastAction().State().Activities

	if activitiesState == nil {
		return false
	}

	if len(activitiesState.Ids) == 0 {
		return false
	}

	return c.actions.CanDo(ctx, actor, actions.ActionTypeCompleteActivity)
}

func (c *ChooseActivity) Subscribe(
	_ context.Context,
	actor *player.Actor,
	effectCtx effects.Context,
	callback effects.Callback,
) ([]event.Unsubscribe, error) {
	return []event.Unsubscribe{
		actor.Events().OnAfterItemUse(effectCtx.InvItemID).BindFuncWithPriority(func(ctx context.Context, e *events.OnAfterItemUseEvent) error {
			activityId, ok := e.Data["activity_id"].(string)
			if !ok {
				return errors.New("invalid activity_id")
			}

			lasAction := actor.Player().LastAction()
			previousActivityId := lasAction.Activity()

			activitiesState := lasAction.State().Activities
			if activitiesState == nil {
				return errs.ErrNoActiveActivity
			}

			if !slices.Contains(activitiesState.Ids, activityId) {
				return errors.New("activity_id not found in items list")
			}

			previousActivity, newActivity, err := activity_changed.GetActivities(ctx, c.activities, previousActivityId, activityId)
			if err != nil {
				return err
			}

			lasAction.SetActivity(activityId)

			_, err = activity_changed.RecordActivityChange(ctx, c.playerEvents, actor.Player(), previousActivity, newActivity)
			if err != nil {
				return err
			}

			callback(ctx)

			return e.Next()
		}, effectCtx.Priority),
	}, nil
}
