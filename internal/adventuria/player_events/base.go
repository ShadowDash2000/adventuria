package player_events

import (
	"adventuria/internal/adventuria/model"
	"bytes"
)

type PlayerEventBase struct {
	t           model.PlayerEventType
	payloadJSON []byte
}

func NewPlayerEventBase(t model.PlayerEventType, data []byte) PlayerEventBase {
	return PlayerEventBase{
		t:           t,
		payloadJSON: bytes.Clone(data),
	}
}

func (p PlayerEventBase) Type() model.PlayerEventType {
	return p.t
}

func (p PlayerEventBase) Payload() []byte {
	return bytes.Clone(p.payloadJSON)
}
