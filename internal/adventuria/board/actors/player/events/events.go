package events

import (
	"adventuria/internal/adventuria/model"
	"adventuria/pkg/event"
)

type Events struct {
	unsubs map[string][]event.Unsubscribe

	onAfterChooseGame      *event.Hook[*OnAfterChooseGameEvent]
	onAfterReroll          *event.Hook[*OnAfterRerollEvent]
	onAfterDrop            *event.Hook[*OnAfterDropEvent]
	onAfterGoToJail        *event.Hook[*OnAfterGoToJailEvent]
	onActivityDone         *event.Hook[*OnActivityDoneEvent]
	onActivityDrop         *event.Hook[*OnActivityDropEvent]
	onAfterDone            *event.Hook[*OnAfterDoneEvent]
	onBeforeRerollCheck    *event.Hook[*OnBeforeRerollCheckEvent]
	onBeforeRoll           *event.Hook[*OnBeforeRollEvent]
	onBeforeRollMove       *event.Hook[*OnBeforeRollMoveEvent]
	onAfterRoll            *event.Hook[*OnAfterRollEvent]
	onAfterWheelRoll       *event.Hook[*OnAfterWheelRollEvent]
	onAfterItemRoll        *event.Hook[*OnAfterItemRollEvent]
	onAfterItemUse         *event.Hook[*OnAfterItemUseEvent]
	onNewLap               *event.Hook[*OnNewLapEvent]
	onBeforeNextStep       *event.Hook[*OnBeforeNextStepEvent]
	onAfterAction          *event.Hook[*OnAfterActionEvent]
	onAfterApplyMovement   *event.Hook[*OnAfterApplyMovementEvent]
	onMovementFinished     *event.Hook[*OnMovementFinishedEvent]
	onBeforeCurrentCell    *event.Hook[*OnBeforeCurrentCellEvent]
	onBeforeItemAdd        *event.Hook[*OnBeforeItemAddEvent]
	onAfterItemAdd         *event.Hook[*OnAfterItemAddEvent]
	onItemBuy              *event.Hook[*OnItemBuyEvent]
	onPartialEnergyRefill  *event.Hook[*OnPartialEnergyRefillEvent]
	onFullEnergyRefill     *event.Hook[*OnFullEnergyRefillEvent]
	onBeforeTeleportOnCell *event.Hook[*OnBeforeTeleportOnCellEvent]
	onWorldChanged         *event.Hook[*OnWorldChangedEvent]
}

func NewEvents() *Events {
	return &Events{
		onAfterChooseGame:      &event.Hook[*OnAfterChooseGameEvent]{},
		onAfterReroll:          &event.Hook[*OnAfterRerollEvent]{},
		onAfterDrop:            &event.Hook[*OnAfterDropEvent]{},
		onAfterGoToJail:        &event.Hook[*OnAfterGoToJailEvent]{},
		onActivityDone:         &event.Hook[*OnActivityDoneEvent]{},
		onActivityDrop:         &event.Hook[*OnActivityDropEvent]{},
		onAfterDone:            &event.Hook[*OnAfterDoneEvent]{},
		onBeforeRerollCheck:    &event.Hook[*OnBeforeRerollCheckEvent]{},
		onBeforeRoll:           &event.Hook[*OnBeforeRollEvent]{},
		onBeforeRollMove:       &event.Hook[*OnBeforeRollMoveEvent]{},
		onAfterRoll:            &event.Hook[*OnAfterRollEvent]{},
		onAfterWheelRoll:       &event.Hook[*OnAfterWheelRollEvent]{},
		onAfterItemRoll:        &event.Hook[*OnAfterItemRollEvent]{},
		onAfterItemUse:         &event.Hook[*OnAfterItemUseEvent]{},
		onNewLap:               &event.Hook[*OnNewLapEvent]{},
		onBeforeNextStep:       &event.Hook[*OnBeforeNextStepEvent]{},
		onAfterAction:          &event.Hook[*OnAfterActionEvent]{},
		onAfterApplyMovement:   &event.Hook[*OnAfterApplyMovementEvent]{},
		onMovementFinished:     &event.Hook[*OnMovementFinishedEvent]{},
		onBeforeCurrentCell:    &event.Hook[*OnBeforeCurrentCellEvent]{},
		onBeforeItemAdd:        &event.Hook[*OnBeforeItemAddEvent]{},
		onAfterItemAdd:         &event.Hook[*OnAfterItemAddEvent]{},
		onItemBuy:              &event.Hook[*OnItemBuyEvent]{},
		onPartialEnergyRefill:  &event.Hook[*OnPartialEnergyRefillEvent]{},
		onFullEnergyRefill:     &event.Hook[*OnFullEnergyRefillEvent]{},
		onBeforeTeleportOnCell: &event.Hook[*OnBeforeTeleportOnCellEvent]{},
		onWorldChanged:         &event.Hook[*OnWorldChangedEvent]{},
	}
}

func (e *Events) AddUnsubs(key string, unsubs ...event.Unsubscribe) {
	if e.unsubs == nil {
		e.unsubs = make(map[string][]event.Unsubscribe)
	}
	e.unsubs[key] = append(e.unsubs[key], unsubs...)
}

func (e *Events) Unsubscribe(key string) {
	if unsubs, ok := e.unsubs[key]; ok {
		for _, unsub := range unsubs {
			unsub()
		}
		delete(e.unsubs, key)
	}
}

func (e *Events) Close() {
	for _, unsubs := range e.unsubs {
		for _, unsub := range unsubs {
			unsub()
		}
	}
	e.unsubs = nil
}

func (e *Events) OnAfterChooseGame() *event.Hook[*OnAfterChooseGameEvent] {
	return e.onAfterChooseGame
}

func (e *Events) OnAfterReroll() *event.Hook[*OnAfterRerollEvent] {
	return e.onAfterReroll
}

func (e *Events) OnAfterDrop() *event.Hook[*OnAfterDropEvent] {
	return e.onAfterDrop
}

func (e *Events) OnAfterGoToJail() *event.Hook[*OnAfterGoToJailEvent] {
	return e.onAfterGoToJail
}

func (e *Events) OnActivityDone() *event.Hook[*OnActivityDoneEvent] {
	return e.onActivityDone
}

func (e *Events) OnActivityDrop() *event.Hook[*OnActivityDropEvent] {
	return e.onActivityDrop
}

func (e *Events) OnAfterDone() *event.Hook[*OnAfterDoneEvent] {
	return e.onAfterDone
}

func (e *Events) OnBeforeRerollCheck() *event.Hook[*OnBeforeRerollCheckEvent] {
	return e.onBeforeRerollCheck
}

func (e *Events) OnBeforeRoll() *event.Hook[*OnBeforeRollEvent] {
	return e.onBeforeRoll
}

func (e *Events) OnBeforeRollMove() *event.Hook[*OnBeforeRollMoveEvent] {
	return e.onBeforeRollMove
}

func (e *Events) OnAfterRoll() *event.Hook[*OnAfterRollEvent] {
	return e.onAfterRoll
}

func (e *Events) OnAfterWheelRoll() *event.Hook[*OnAfterWheelRollEvent] {
	return e.onAfterWheelRoll
}

func (e *Events) OnAfterItemRoll() *event.Hook[*OnAfterItemRollEvent] {
	return e.onAfterItemRoll
}

func (e *Events) OnAfterItemUse(tags ...string) *event.TaggedHook[*OnAfterItemUseEvent] {
	return event.NewTaggedHook(e.onAfterItemUse, tags...)
}

func (e *Events) OnNewLap() *event.Hook[*OnNewLapEvent] {
	return e.onNewLap
}

func (e *Events) OnBeforeNextStep() *event.Hook[*OnBeforeNextStepEvent] {
	return e.onBeforeNextStep
}

func (e *Events) OnAfterAction() *event.Hook[*OnAfterActionEvent] {
	return e.onAfterAction
}

func (e *Events) OnAfterApplyMovement() *event.Hook[*OnAfterApplyMovementEvent] {
	return e.onAfterApplyMovement
}

func (e *Events) OnMovementFinished() *event.Hook[*OnMovementFinishedEvent] {
	return e.onMovementFinished
}

func (e *Events) OnBeforeCurrentCell() *event.Hook[*OnBeforeCurrentCellEvent] {
	return e.onBeforeCurrentCell
}

func (e *Events) OnBeforeItemAdd() *event.Hook[*OnBeforeItemAddEvent] {
	return e.onBeforeItemAdd
}

func (e *Events) OnAfterItemAdd(tags ...string) *event.TaggedHook[*OnAfterItemAddEvent] {
	return event.NewTaggedHook(e.onAfterItemAdd, tags...)
}

func (e *Events) OnItemBuy() *event.Hook[*OnItemBuyEvent] {
	return e.onItemBuy
}

func (e *Events) OnPartialEnergyRefill() *event.Hook[*OnPartialEnergyRefillEvent] {
	return e.onPartialEnergyRefill
}

func (e *Events) OnFullEnergyRefill() *event.Hook[*OnFullEnergyRefillEvent] {
	return e.onFullEnergyRefill
}

func (e *Events) OnBeforeTeleportOnCell() *event.Hook[*OnBeforeTeleportOnCellEvent] {
	return e.onBeforeTeleportOnCell
}

func (e *Events) OnWorldChanged() *event.Hook[*OnWorldChangedEvent] {
	return e.onWorldChanged
}

type OnAfterChooseGameEvent struct {
	event.Event
}
type OnAfterRerollEvent struct {
	event.Event
}
type OnBeforeRerollCheckEvent struct {
	event.Event
	IsRerollBlocked bool
}
type OnAfterDropEvent struct {
	event.Event
}
type OnAfterGoToJailEvent struct {
	event.Event
}
type OnActivityDoneEvent struct {
	event.Event
	Mode   model.EffectRunMode
	Result *model.ActivityDoneResult
}
type OnActivityDropEvent struct {
	event.Event
	Mode   model.EffectRunMode
	Result *model.ActivityDropResult
}
type OnAfterDoneEvent struct {
	event.Event
	CurrentCell *model.CellInfo
}
type OnBeforeRollEvent struct {
	event.Event
	Dices []model.Dice
}
type OnBeforeRollMoveEvent struct {
	event.Event
	N int
}
type OnAfterRollEvent struct {
	event.Event
	Dices []model.Dice
	N     int
}
type OnAfterWheelRollEvent struct {
	event.Event
	ItemId string
}
type OnAfterItemRollEvent struct {
	event.Event
	ItemId string
}
type OnAfterItemUseEvent struct {
	event.Event
	InvItemId string
	Data      map[string]any
}

func (e *OnAfterItemUseEvent) Tags() []string {
	if e == nil {
		return nil
	}

	return []string{e.InvItemId}
}

type OnBeforeItemAddEvent struct {
	event.Event
	ItemRecord    *model.Item
	ShouldAddItem bool
}
type OnAfterItemAddEvent struct {
	event.Event
	Item *model.InventoryItem
}

func (e *OnAfterItemAddEvent) Tags() []string {
	if e == nil {
		return nil
	}

	return []string{e.Item.Inventory().ID()}
}

type OnNewLapEvent struct {
	event.Event
	Laps int
}
type OnBeforeNextStepEvent struct {
	event.Event
	NextStepType string
	CurrentCell  *model.CellInfo
}
type OnAfterActionEvent struct {
	event.Event
}
type OnAfterApplyMovementEvent struct {
	event.Event
	Steps int
}
type OnMovementFinishedEvent struct {
	event.Event
	Position model.ActorPosition
}
type OnBeforeCurrentCellEvent struct {
	event.Event
	CurrentCell *model.CellInfo
}
type OnItemBuyEvent struct {
	event.Event
	Mode   model.EffectRunMode
	Result *BuyResult
}
type OnPartialEnergyRefillEvent struct {
	event.Event
	Mode   model.EffectRunMode
	Result *PartialEnergyRefillResult
}
type OnFullEnergyRefillEvent struct {
	event.Event
	Mode   model.EffectRunMode
	Result *FullEnergyRefillResult
}
type OnBeforeTeleportOnCellEvent struct {
	event.Event
	CellId       string
	SkipTeleport bool
}
type OnWorldChangedEvent struct {
	event.Event
	OldWorldId string
	NewWorldId string
}
