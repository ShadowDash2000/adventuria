package points_multiplier

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"context"
	"testing"
)

func TestPointsMultiplier_CanUse(t *testing.T) {
	ctx := t.Context()
	factory := player.NewFactory(nil, nil)
	eff := &PointsMultiplier{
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

func TestPointsMultiplier_Subscribe(t *testing.T) {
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

	t.Run("on done - multiply points", func(t *testing.T) {
		actor, called, callback := setup()

		eff := &PointsMultiplier{
			EffectBase: effects.NewEffectBase(
				model.RestoreEffectInfo(model.EffectData{
					Id:   "eff1",
					Type: Type,
				}),
			),
			payload: Payload{
				MultiplierPercent: 200,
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

		if e.Result.Points() != 200 {
			t.Errorf("Expected CellPoints 200, got %d", e.Result.Points())
		}
	})
}
