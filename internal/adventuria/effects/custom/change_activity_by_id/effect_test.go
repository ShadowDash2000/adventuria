package change_activity_by_id

import (
	"adventuria/internal/adventuria/actions"
	actionsMocks "adventuria/internal/adventuria/actions/mocks"
	activitiesMocks "adventuria/internal/adventuria/activities/mocks"
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	playerEventsMocks "adventuria/internal/adventuria/player_events/mocks"
	"context"
	"testing"
)

func TestChangeGameById_CanUse(t *testing.T) {
	ctx := t.Context()
	factory := player.NewFactory(nil, nil)

	setup := func() (*ChangeActivityById, *actionsMocks.Actions) {
		mActions := &actionsMocks.Actions{}
		mActivities := &activitiesMocks.Activities{}
		eff := &ChangeActivityById{
			EffectBase: effects.NewEffectBase(model.RestoreEffectInfo(model.EffectData{
				Id:   "eff1",
				Type: Type,
			})),
			actions:    mActions,
			activities: mActivities,
		}
		return eff, mActions
	}

	t.Run("success", func(t *testing.T) {
		eff, mActions := setup()
		lastAction := model.RestoreAction(model.ActionData{
			State: model.ActionState{
				ActivityCompletion: &model.ActionActivityCompletionState{
					IsChangeActivityAllowed: true,
				},
			},
		})
		actor := factory.New(events.NewEvents(), model.RestorePlayer(
			model.PlayerData{},
			&model.PlayerProgress{},
			lastAction,
			nil,
			nil,
		))

		mActions.CanDoFunc = func(ctx context.Context, actor *player.Actor, t model.ActionType) bool {
			return true
		}

		if !eff.CanUse(ctx, actor) {
			t.Error("CanUse should return true")
		}
	})

	t.Run("change game not allowed on cell", func(t *testing.T) {
		eff, _ := setup()
		lastAction := model.RestoreAction(model.ActionData{
			State: model.ActionState{
				ActivityCompletion: &model.ActionActivityCompletionState{
					IsChangeActivityAllowed: false,
				},
			},
		})
		actor := factory.New(events.NewEvents(), model.RestorePlayer(
			model.PlayerData{},
			&model.PlayerProgress{},
			lastAction,
			nil,
			nil,
		))

		if eff.CanUse(ctx, actor) {
			t.Error("CanUse should return false when change game is not allowed on cell")
		}
	})

	t.Run("cannot drop", func(t *testing.T) {
		eff, mActions := setup()
		lastAction := model.RestoreAction(model.ActionData{
			State: model.ActionState{
				ActivityCompletion: &model.ActionActivityCompletionState{
					IsChangeActivityAllowed: true,
				},
			},
		})
		actor := factory.New(events.NewEvents(), model.RestorePlayer(
			model.PlayerData{},
			&model.PlayerProgress{},
			lastAction,
			nil,
			nil,
		))

		mActions.CanDoFunc = func(ctx context.Context, actor *player.Actor, actionType model.ActionType) bool {
			if actionType == actions.ActionTypeDrop {
				return false
			}
			return true
		}

		if eff.CanUse(ctx, actor) {
			t.Error("CanUse should return false when cannot drop")
		}
	})

	t.Run("cannot done", func(t *testing.T) {
		eff, mActions := setup()
		lastAction := model.RestoreAction(model.ActionData{
			State: model.ActionState{
				ActivityCompletion: &model.ActionActivityCompletionState{
					IsChangeActivityAllowed: true,
				},
			},
		})
		actor := factory.New(events.NewEvents(), model.RestorePlayer(
			model.PlayerData{},
			&model.PlayerProgress{},
			lastAction,
			nil,
			nil,
		))

		mActions.CanDoFunc = func(ctx context.Context, actor *player.Actor, actionType model.ActionType) bool {
			if actionType == actions.ActionTypeDone {
				return false
			}
			return true
		}

		if eff.CanUse(ctx, actor) {
			t.Error("CanUse should return false when cannot done")
		}
	})
}

func TestChangeGameById_Subscribe(t *testing.T) {
	ctx := t.Context()
	factory := player.NewFactory(nil, nil)

	setup := func() (*player.Actor, *bool, func(context.Context)) {
		events := events.NewEvents()
		player := model.RestorePlayer(
			model.PlayerData{Id: "p1"},
			model.RestorePlayerProgress(model.PlayerProgressData{
				Season: "season",
			}),
			model.RestoreAction(model.ActionData{
				Activity: "game1",
			}),
			nil,
			nil,
		)
		var callbackCalled bool
		callback := func(ctx context.Context) {
			callbackCalled = true
		}
		return factory.New(events, player), &callbackCalled, callback
	}

	effectCtx := effects.Context{
		InvItemID: "trigger_item",
		Priority:  10,
	}

	t.Run("OnAfterItemUse - successful activity change", func(t *testing.T) {
		actor, called, callback := setup()

		eff := &ChangeActivityById{
			EffectBase: effects.NewEffectBase(
				model.RestoreEffectInfo(model.EffectData{
					Id:   "eff1",
					Type: Type,
				}),
			),
			payload: Payload{
				ActivityId: "new_game_id",
			},
			activities: &activitiesMocks.Activities{
				GetByIDsFunc: func(ctx context.Context, ids []string) ([]*model.Activity, error) {
					return []*model.Activity{
						model.RestoreActivity(model.ActivityData{
							Id:   "new_game_id",
							Name: "New Game",
						}),
						model.RestoreActivity(model.ActivityData{
							Id:   "game1",
							Name: "Game 1",
						}),
					}, nil
				},
			},
			playerEvents: &playerEventsMocks.PlayerEvents{
				SaveFunc: func(ctx context.Context, playerEvent *model.PlayerEventInfo) (*model.PlayerEventInfo, error) {
					return nil, nil
				},
			},
		}

		_, err := eff.Subscribe(ctx, actor, effectCtx, callback)
		if err != nil {
			t.Fatalf("Subscribe failed: %v", err)
		}

		err = actor.Events().OnAfterItemUse().Trigger(ctx, &events.OnAfterItemUseEvent{
			InvItemId: "trigger_item",
		})
		if err != nil {
			t.Errorf("Trigger failed: %v", err)
		}

		if !*called {
			t.Error("Callback was not called")
		}

		if actor.Player().LastAction().Activity() != "new_game_id" {
			t.Errorf("Expected activity 'new_game_id', got '%s'", actor.Player().LastAction().Activity())
		}
	})

	t.Run("OnAfterMove - call callback", func(t *testing.T) {
		actor, called, callback := setup()
		eff := &ChangeActivityById{}

		_, err := eff.Subscribe(ctx, actor, effectCtx, callback)
		if err != nil {
			t.Fatalf("Subscribe failed: %v", err)
		}

		err = actor.Events().OnAfterApplyMovement().Trigger(ctx, &events.OnAfterApplyMovementEvent{})
		if err != nil {
			t.Errorf("Trigger failed: %v", err)
		}

		if !*called {
			t.Error("Callback was not called")
		}
	})
}
