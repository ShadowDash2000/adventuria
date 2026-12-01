package change_dices

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/model"
	"context"
	"testing"
)

func TestChangeDices_CanUse(t *testing.T) {
	ctx := t.Context()
	factory := player.NewFactory(nil, nil)
	eff := &ChangeDices{
		EffectBase: effects.NewEffectBase(
			model.RestoreEffectInfo(model.EffectData{
				Id:   "eff1",
				Type: Type,
			}),
		),
	}

	t.Run("success", func(t *testing.T) {
		player := model.RestorePlayer(
			model.PlayerData{},
			&model.PlayerProgress{},
			nil,
			nil,
			nil,
		)

		actor := factory.New(events.NewEvents(), player)

		if !eff.CanUse(ctx, actor) {
			t.Error("CanUse should return true")
		}
	})
}

func TestChangeDices_Subscribe(t *testing.T) {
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

	t.Run("successful dice change", func(t *testing.T) {
		actor, called, callback := setup()

		eff := &ChangeDices{
			EffectBase: effects.NewEffectBase(
				model.RestoreEffectInfo(model.EffectData{
					Id:   "eff1",
					Type: Type,
				}),
			),
			payload: Payload{
				dices: []model.Dice{
					model.DiceD4(),
					model.DiceD4(),
				},
			},
		}

		_, err := eff.Subscribe(ctx, actor, effectCtx, callback)
		if err != nil {
			t.Fatalf("Subscribe failed: %v", err)
		}

		e := &events.OnBeforeRollEvent{
			Dices: []model.Dice{model.DiceD6()},
		}
		err = actor.Events().OnBeforeRoll().Trigger(ctx, e)
		if err != nil {
			t.Errorf("Trigger failed: %v", err)
		}

		if !*called {
			t.Error("Callback was not called")
		}

		if len(e.Dices) != 2 {
			t.Errorf("Expected 2 dices, got %d", len(e.Dices))
		}

		for _, d := range e.Dices {
			if d != model.DiceD4() {
				t.Errorf("Expected d4, got %v", d)
			}
		}
	})
}
