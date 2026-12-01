package cell_points_divide

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"context"
	"testing"
)

func TestCellPointsDivide_CanUse(t *testing.T) {
	ctx := t.Context()
	factory := player.NewFactory(nil, nil)
	eff := &CellPointsDivide{
		EffectBase: effects.NewEffectBase(
			model.RestoreEffectInfo(model.EffectData{
				Id:   "eff1",
				Type: Type,
			}),
		),
	}

	t.Run("success", func(t *testing.T) {
		actor := factory.New(events.NewEvents(), model.RestorePlayer(
			model.PlayerData{},
			&model.PlayerProgress{},
			nil,
			nil,
			nil,
		))

		if !eff.CanUse(ctx, actor) {
			t.Error("CanUse should return true")
		}
	})
}

func TestCellPointsDivide_Subscribe(t *testing.T) {
	ctx := t.Context()
	factory := player.NewFactory(nil, nil)

	setup := func() (*player.Actor, *bool, func(context.Context)) {
		events := events.NewEvents()
		player := model.RestorePlayer(
			model.PlayerData{Id: "p1"},
			&model.PlayerProgress{},
			nil,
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
		Priority: 10,
	}

	t.Run("on done - divide points", func(t *testing.T) {
		actor, called, callback := setup()

		eff := &CellPointsDivide{
			EffectBase: effects.NewEffectBase(
				model.RestoreEffectInfo(model.EffectData{
					Id:   "eff1",
					Type: Type,
				}),
			),
			payload: Payload{
				Divider: 2,
			},
		}

		_, err := eff.Subscribe(ctx, actor, effectCtx, callback)
		if err != nil {
			t.Fatalf("Subscribe failed: %v", err)
		}

		e := &events.OnActivityDoneEvent{
			Mode: model.EffectRunModeApply,
			Result: model.NewActivityDoneResult(model.ActivityDoneResultData{
				Points: 100,
			}),
		}
		err = actor.Events().OnActivityDone().Trigger(ctx, e)
		if err != nil {
			t.Errorf("Trigger failed: %v", err)
		}

		if !*called {
			t.Error("Callback was not called")
		}

		if e.Result.Points() != 50 {
			t.Errorf("Expected CellPoints 50, got %d", e.Result.Points())
		}
	})

	t.Run("on after move - call callback", func(t *testing.T) {
		actor, called, callback := setup()

		eff := &CellPointsDivide{
			EffectBase: effects.NewEffectBase(
				model.RestoreEffectInfo(model.EffectData{
					Id:   "eff1",
					Type: Type,
				}),
			),
			payload: Payload{
				Divider: 2,
			},
		}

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
