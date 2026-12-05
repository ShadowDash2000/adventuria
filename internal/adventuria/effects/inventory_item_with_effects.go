package effects

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/items/delete_triggers"
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
	"context"
)

type InventoryItemWithEffects struct {
	model.InventoryItem
	effects []Effect

	effectsChanged bool
	shouldDelete   bool
	subscribed     bool
	currentActor   *player.Actor
}

func RestoreInventoryItemWithEffects(inventory *model.Inventory, item *model.Item, effects []Effect) *InventoryItemWithEffects {
	return &InventoryItemWithEffects{
		InventoryItem:  *model.RestoreInventoryItem(inventory, item),
		effects:        effects,
		effectsChanged: false,
	}
}

func (i *InventoryItemWithEffects) Effects() []Effect {
	return i.effects
}

func (i *InventoryItemWithEffects) CanUse(ctx context.Context, actor *player.Actor) bool {
	if i.Inventory().IsActive() {
		return false
	}

	for _, effect := range i.effects {
		if !effect.CanUse(ctx, actor) {
			return false
		}
	}

	return true
}

func (i *InventoryItemWithEffects) ApplyEffect(effect Effect) {
	i.Inventory().AddAppliedEffects(effect.Data().ID())
	i.effectsChanged = true
}

func (i *InventoryItemWithEffects) AllEffectsApplied() bool {
	return i.Inventory().AppliedEffectsCount() >= i.Item().EffectsCount()
}

func (i *InventoryItemWithEffects) Subscribe(ctx context.Context, actor *player.Actor) (err error) {
	if i.subscribed {
		panic("already subscribed")
	}
	if i.shouldDelete {
		panic("cannot subscribe effects of item marked for deletion")
	}

	i.subscribed = true
	i.currentActor = actor
	defer func() {
		if err != nil {
			i.Unsubscribe()
		}
	}()

	unappliedEffects := i.UnappliedEffects()
	unappliedEffectsMap := make(map[string]struct{}, len(unappliedEffects))
	for _, effectId := range unappliedEffects {
		unappliedEffectsMap[effectId] = struct{}{}
	}

	for _, effect := range i.effects {
		effectId := effect.Data().ID()
		_, ok := unappliedEffectsMap[effectId]
		if !ok {
			continue
		}

		unsubKey := i.Inventory().ID() + ":" + effectId

		var unsubs []event.Unsubscribe
		unsubs, err = effect.Subscribe(
			ctx,
			actor,
			Context{
				InvItemID: i.Inventory().ID(),
				Priority:  0,
			},
			func(ctx context.Context) {
				actor.Events().Unsubscribe(unsubKey)
				i.effectCallback(actor, effect)
			},
		)
		if err != nil {
			return err
		}

		actor.Events().AddUnsubs(unsubKey, unsubs...)
	}

	triggerCtx := delete_triggers.NewContext(i.Inventory().ID())
	for _, triggerType := range i.Item().DeleteTriggers() {
		unsubKey := i.Inventory().ID() + ":" + string(triggerType)

		var unsub event.Unsubscribe
		unsub, err = delete_triggers.Subscribe(triggerCtx, actor, triggerType, func() {
			actor.Player().LastAction().State().UsedItems.Add(model.ActionUsedItemState{
				Id: i.Item().ID(),
			})

			i.MarkForDeletion()
		})
		if err != nil {
			return err
		}

		actor.Events().AddUnsubs(unsubKey, unsub)
	}

	return nil
}

func (i *InventoryItemWithEffects) effectCallback(actor *player.Actor, effect Effect) {
	i.ApplyEffect(effect)

	if !i.AllEffectsApplied() {
		return
	}

	actor.Player().LastAction().State().UsedItems.Add(model.ActionUsedItemState{
		Id: i.Item().ID(),
	})

	i.MarkForDeletion()
}

func (i *InventoryItemWithEffects) Unsubscribe() {
	if !i.subscribed {
		return
	}

	for _, effectId := range i.Item().Effects() {
		i.currentActor.Events().Unsubscribe(i.Inventory().ID() + ":" + effectId)
	}

	for _, triggerType := range i.Item().DeleteTriggers() {
		i.currentActor.Events().Unsubscribe(i.Inventory().ID() + ":" + string(triggerType))
	}

	i.subscribed = false
	i.currentActor = nil
}

func (i *InventoryItemWithEffects) MarkForDeletion() {
	if i.shouldDelete {
		return
	}

	i.shouldDelete = true
	i.Unsubscribe()
}
