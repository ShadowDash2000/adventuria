package delete_triggers

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"fmt"
)

var registry = &Registry{triggers: map[model.ItemDeleteTrigger]DeleteTrigger{
	"activity_done": &ActivityDone{},
	"activity_drop": &ActivityDrop{},
	"game_done":     &GameDone{},
	"item_use":      &ItemUse{},
	"item_add":      &ItemAdd{},
	"movement":      &Movement{},
}}

type Registry struct {
	triggers map[model.ItemDeleteTrigger]DeleteTrigger
}

func (r *Registry) Get(t model.ItemDeleteTrigger) (DeleteTrigger, bool) {
	trigger, ok := r.triggers[t]
	return trigger, ok
}

func (r *Registry) Subscribe(ctx *Context, actor *player.Actor, t model.ItemDeleteTrigger, fn func()) (event.Unsubscribe, error) {
	trigger, ok := r.Get(t)
	if !ok {
		return nil, fmt.Errorf("%w: %s", errs.ErrUnknownDeleteTriggerType, t)
	}
	return trigger.Bind(ctx, actor, fn), nil
}

func Subscribe(ctx *Context, actor *player.Actor, t model.ItemDeleteTrigger, fn func()) (event.Unsubscribe, error) {
	return registry.Subscribe(ctx, actor, t, fn)
}
