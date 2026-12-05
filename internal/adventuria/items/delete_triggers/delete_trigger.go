package delete_triggers

import (
	"adventuria/internal/adventuria/board/actors/player"
	"adventuria/pkg/event"
)

type DeleteTrigger interface {
	Bind(ctx *Context, actor *player.Actor, fn func()) event.Unsubscribe
}
