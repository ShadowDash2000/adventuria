package change_game_price_filter

import (
	"adventuria/internal/adventuria/actions"
	actionsMocks "adventuria/internal/adventuria/actions/mocks"
	activitiesMocks "adventuria/internal/adventuria/activities/mocks"
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/cells"
	cellsMocks "adventuria/internal/adventuria/cells/mocks"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"context"
	"testing"
)

func TestChangeGamePriceFilter_CanUse(t *testing.T) {
	ctx := t.Context()
	factory := player.NewFactory(nil, nil)

	setup := func() (*ChangeGamePriceFilter, *actionsMocks.Actions, *activitiesMocks.Activities) {
		mActions := &actionsMocks.Actions{}
		mActivities := &activitiesMocks.Activities{}

		eff := &ChangeGamePriceFilter{
			EffectBase: effects.NewEffectBase(
				model.RestoreEffectInfo(model.EffectData{
					Id:   "eff1",
					Type: Type,
				}),
			),
			actions:    mActions,
			activities: mActivities,
		}

		return eff, mActions, mActivities
	}

	t.Run("success", func(t *testing.T) {
		eff, mActions, _ := setup()
		lastAction := model.RestoreAction(model.ActionData{
			State: model.ActionState{
				ActivityCompletion: &model.ActionActivityCompletionState{
					IsCustomFilterAllowed: true,
				},
				ActivityFilter: &model.ActivityFilter{
					Type: model.ActivityTypeGame,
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
			return t == actions.ActionTypeRollWheel
		}

		if !eff.CanUse(ctx, actor) {
			t.Error("CanUse should return true")
		}
	})

	t.Run("cannot roll wheel", func(t *testing.T) {
		eff, mActions, _ := setup()
		actor := factory.New(events.NewEvents(), model.RestorePlayer(
			model.PlayerData{},
			&model.PlayerProgress{},
			nil,
			nil,
			nil,
		))

		mActions.CanDoFunc = func(ctx context.Context, actor *player.Actor, t model.ActionType) bool {
			return false
		}

		if eff.CanUse(ctx, actor) {
			t.Error("CanUse should return false")
		}
	})

	t.Run("wrong activity filter type", func(t *testing.T) {
		eff, mActions, _ := setup()
		lastAction := model.RestoreAction(model.ActionData{
			State: model.ActionState{
				ActivityFilter: &model.ActivityFilter{
					Type: model.ActivityTypeGym,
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

		if eff.CanUse(ctx, actor) {
			t.Error("CanUse should return false")
		}
	})

	t.Run("custom filter not allowed", func(t *testing.T) {
		eff, mActions, _ := setup()
		lastAction := model.RestoreAction(model.ActionData{
			State: model.ActionState{
				ActivityCompletion: &model.ActionActivityCompletionState{
					IsCustomFilterAllowed: false,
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

		if eff.CanUse(ctx, actor) {
			t.Error("CanUse should return false")
		}
	})

	t.Run("filter has activities", func(t *testing.T) {
		eff, mActions, mActivities := setup()
		lastAction := model.RestoreAction(model.ActionData{
			State: model.ActionState{
				ActivityFilter: &model.ActivityFilter{
					Activities: []string{"act1"},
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

		mActivities.GetRandomIDsByFilterFunc = func(ctx context.Context, filter model.ActivityFilter) ([]string, error) {
			return []string{"act1"}, nil
		}

		if eff.CanUse(ctx, actor) {
			t.Error("CanUse should return false")
		}
	})
}

func TestChangeGamePriceFilter_Subscribe(t *testing.T) {
	ctx := t.Context()
	factory := player.NewFactory(nil, nil)

	setup := func(payload Payload) (
		*ChangeGamePriceFilter,
		*player.Actor,
		*bool,
		effects.Callback,
		*cellsMocks.Cells,
		*activitiesMocks.Activities,
	) {
		mActions := &actionsMocks.Actions{}
		mCells := &cellsMocks.Cells{}
		mActivities := &activitiesMocks.Activities{}

		eff := &ChangeGamePriceFilter{
			EffectBase: effects.NewEffectBase(
				model.RestoreEffectInfo(model.EffectData{
					Id:   "eff1",
					Type: Type,
				}),
			),
			payload:    payload,
			actions:    mActions,
			activities: mActivities,
		}

		events := events.NewEvents()
		action := model.RestoreAction(model.ActionData{
			State: model.ActionState{
				ActivityCompletion: &model.ActionActivityCompletionState{
					IsCustomFilterAllowed: true,
				},
				ActivityFilter: &model.ActivityFilter{
					Type: model.ActivityTypeGame,
				},
			},
		})
		player := model.RestorePlayer(
			model.PlayerData{Id: "p1"},
			&model.PlayerProgress{},
			action,
			nil,
			nil,
		)

		var callbackCalled bool
		callback := func(ctx context.Context) {
			callbackCalled = true
		}

		return eff, factory.New(events, player), &callbackCalled, callback, mCells, mActivities
	}

	effectCtx := effects.Context{
		InvItemID: "item1",
		Priority:  10,
	}

	t.Run("usable min price", func(t *testing.T) {
		eff, actor, called, callback, mCells, mActivities := setup(Payload{
			Price:     100,
			PriceType: PriceTypeMin,
			UseType:   UseTypeUsable,
		})

		mCell := &cellsMocks.RollableCell{
			Cell: &cellsMocks.Cell{
				CellInfo: model.RestoreCellInfo(model.CellData{Type: cells.CellTypeGame}),
			},
		}
		mCells.GetByPlayerWrappedFunc = func(ctx context.Context, player *model.Player) (cells.Cell, error) {
			return mCell, nil
		}

		mActivities.GetRandomIDsByFilterFunc = func(ctx context.Context, filter model.ActivityFilter) ([]string, error) {
			return []string{"act1"}, nil
		}

		_, err := eff.Subscribe(ctx, actor, effectCtx, callback)
		if err != nil {
			t.Fatalf("Subscribe failed: %v", err)
		}

		err = actor.Events().OnAfterItemUse().Trigger(ctx, &events.OnAfterItemUseEvent{
			InvItemId: "item1",
		})
		if err != nil {
			t.Errorf("Trigger failed: %v", err)
		}

		if !*called {
			t.Error("Callback was not called")
		}

		filter := actor.Player().LastAction().State().ActivityFilter
		if filter.MinPrice != 100 || filter.MaxPrice != -1 {
			t.Errorf("Invalid filter prices: %+v", filter)
		}
	})

	t.Run("unusable max price", func(t *testing.T) {
		eff, actor, called, callback, mCells, mActivities := setup(Payload{
			Price:     500,
			PriceType: PriceTypeMax,
			UseType:   UseTypeUnusable,
		})

		mActions := eff.actions.(*actionsMocks.Actions)
		mActions.CanDoFunc = func(ctx context.Context, actor *player.Actor, t model.ActionType) bool {
			return true
		}

		mCell := &cellsMocks.RollableCell{
			Cell: &cellsMocks.Cell{
				CellInfo: model.RestoreCellInfo(model.CellData{Type: cells.CellTypeGame}),
			},
		}
		mCells.GetByPlayerWrappedFunc = func(ctx context.Context, player *model.Player) (cells.Cell, error) {
			return mCell, nil
		}
		mCells.GetByPlayerFunc = func(ctx context.Context, player *model.Player) (*model.CellInfo, error) {
			return model.RestoreCellInfo(model.CellData{
				Type: cells.CellTypeGame,
			}), nil
		}

		mActivities.GetRandomIDsByFilterFunc = func(ctx context.Context, filter model.ActivityFilter) ([]string, error) {
			return []string{"act1"}, nil
		}

		_, err := eff.Subscribe(ctx, actor, effectCtx, callback)
		if err != nil {
			t.Fatalf("Subscribe failed: %v", err)
		}

		err = actor.Events().OnAfterApplyMovement().Trigger(ctx, &events.OnAfterApplyMovementEvent{})
		if err != nil {
			t.Errorf("Trigger OnAfterMove failed: %v", err)
		}

		if !*called {
			t.Error("Callback was not called on OnAfterMove")
		}

		filter := actor.Player().LastAction().State().ActivityFilter
		if filter.MaxPrice != 500 || filter.MinPrice != -1 {
			t.Errorf("Invalid filter prices: %+v", filter)
		}

		*called = false

		item := model.RestoreInventoryItem(
			model.RestoreInventory(model.InventoryData{Id: "item1"}),
			nil,
		)

		err = actor.Events().OnAfterItemAdd().Trigger(ctx, &events.OnAfterItemAddEvent{
			Item: item,
		})
		if err != nil {
			t.Errorf("Trigger OnAfterItemAdd failed: %v", err)
		}

		if !*called {
			t.Error("Callback was not called on OnAfterItemAdd")
		}
	})
}
