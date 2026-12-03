package effects

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/internal/adventuria/board/actors/player/events"
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"context"
	"errors"
	"log/slog"
)

type repository interface {
	GetByID(ctx context.Context, id string) (*model.EffectInfo, error)
	GetByIDs(ctx context.Context, ids []string) ([]*model.EffectInfo, error)
	GetAllByItemID(ctx context.Context, itemId string) ([]*model.EffectInfo, error)
}

type inventories interface {
	Update(ctx context.Context, inventory *model.Inventory) (*model.Inventory, error)
	DeleteByID(ctx context.Context, id string) error
}

type Effects struct {
	logger      *slog.Logger
	repository  repository
	inventories inventories
}

func NewEffects(logger *slog.Logger, repository repository, inventories inventories) *Effects {
	return &Effects{
		logger:      logger,
		repository:  repository,
		inventories: inventories,
	}
}

func (e *Effects) CreateFromEffectInfo(info *model.EffectInfo) (Effect, error) {
	return Create(info)
}

func (e *Effects) CreateFromEffectInfos(infos []*model.EffectInfo) ([]Effect, error) {
	if len(infos) == 0 {
		return nil, nil
	}

	effects := make([]Effect, len(infos))
	for i, info := range infos {
		effect, err := e.CreateFromEffectInfo(info)
		if err != nil {
			return nil, err
		}
		effects[i] = effect
	}

	return effects, nil
}

func (e *Effects) SubscribeInventoryEffects(ctx context.Context, actor *player.Actor, items []*InventoryItemWithEffects) error {
	for _, item := range items {
		if !item.Inventory().IsActive() {
			continue
		}

		unappliedEffects := item.UnappliedEffects()
		unappliedEffectsMap := make(map[string]struct{}, len(unappliedEffects))
		for _, effectId := range unappliedEffects {
			unappliedEffectsMap[effectId] = struct{}{}
		}

		for _, effect := range item.Effects() {
			effectId := effect.Data().ID()
			_, ok := unappliedEffectsMap[effectId]
			if !ok {
				continue
			}

			unsubKey := item.Inventory().ID() + ":" + effectId

			unsubs, err := effect.Subscribe(
				ctx,
				actor,
				Context{
					InvItemID: item.Inventory().ID(),
					Priority:  0,
				},
				func(ctx context.Context) {
					actor.Events().Unsubscribe(unsubKey)
					e.effectCallback(actor, item, effect)
				},
			)
			if err != nil {
				return err
			}

			actor.Events().AddUnsubs(unsubKey, unsubs...)
		}
	}

	actor.Events().OnAfterAction().BindFuncOnce(func(ctx context.Context, event *events.OnAfterActionEvent) error {
		for _, item := range items {
			if !item.effectsChanged {
				continue
			}

			if item.AllEffectsApplied() {
				err := e.inventories.DeleteByID(ctx, item.Inventory().ID())
				if err != nil && !errors.Is(err, errs.ErrInventoryNotFound) {
					return err
				}
			} else {
				_, err := e.inventories.Update(ctx, item.Inventory())
				if err != nil && !errors.Is(err, errs.ErrInventoryNotFound) {
					return err
				}
			}
		}

		return event.Next()
	})

	return nil
}

func (e *Effects) effectCallback(actor *player.Actor, item *InventoryItemWithEffects, effect Effect) {
	item.ApplyEffect(effect)

	if !item.AllEffectsApplied() {
		return
	}

	actor.Player().LastAction().State().UsedItems.Add(model.ActionUsedItemState{
		Id: item.Item().ID(),
	})

	for _, effectId := range item.Item().Effects() {
		actor.Events().Unsubscribe(item.Inventory().ID() + ":" + effectId)
	}
}

func (e *Effects) SubscribePersistentEffects(ctx context.Context, actor *player.Actor) error {
	for _, effectDef := range GetAllPersistent() {
		unsubs, err := effectDef.Effect().Subscribe(ctx, actor)
		if err != nil {
			return err
		}

		actor.Events().AddUnsubs(actor.Player().ID()+":"+string(effectDef.Type()), unsubs...)
	}
	return nil
}

func (e *Effects) UnsubscribeActiveEffects(events *events.Events, items []*model.InventoryItem) {
	for _, item := range items {
		for _, effectId := range item.Item().Effects() {
			events.Unsubscribe(item.Inventory().ID() + ":" + effectId)
		}
	}
}

func (e *Effects) GetView(ctx context.Context, actor *player.Actor, id string) (any, error) {
	effect, err := e.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	effectWithView, ok := effect.(View)
	if !ok {
		return nil, nil
	}

	return effectWithView.GetView(ctx, actor)
}

func (e *Effects) GetByID(ctx context.Context, id string) (Effect, error) {
	effectInfo, err := e.repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return e.CreateFromEffectInfo(effectInfo)
}

func (e *Effects) GetByIDs(ctx context.Context, ids []string) ([]Effect, error) {
	effects, err := e.repository.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	return e.CreateFromEffectInfos(effects)
}

func (e *Effects) GetAllByItemID(ctx context.Context, itemId string) ([]Effect, error) {
	effectInfos, err := e.repository.GetAllByItemID(ctx, itemId)
	if err != nil {
		return nil, err
	}
	return e.CreateFromEffectInfos(effectInfos)
}
