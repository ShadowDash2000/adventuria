package item_received

import (
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_events"
)

var _ model.PlayerEvent = (*ItemReceived)(nil)

const Type model.PlayerEventType = "item_received"

type ItemReceived struct {
	player_events.PlayerEventBase
	payload Payload
}

func NewDef() player_events.PlayerEventDef {
	return player_events.NewPlayerEvent(
		Type,
		func(data []byte) (model.PlayerEvent, error) {
			return NewFromJSON(data)
		},
	)
}

func New(payload Payload) (*ItemReceived, error) {
	payload = payload.clone()

	err := payload.validate()
	if err != nil {
		return nil, err
	}

	encoded, err := payload.Marshal()
	if err != nil {
		return nil, err
	}

	return &ItemReceived{
		PlayerEventBase: player_events.NewPlayerEventBase(Type, encoded),
		payload:         payload,
	}, nil
}

func NewFromJSON(data []byte) (*ItemReceived, error) {
	payload, err := NewPayloadFromJSON(data)
	if err != nil {
		return nil, err
	}

	return &ItemReceived{
		PlayerEventBase: player_events.NewPlayerEventBase(Type, data),
		payload:         payload,
	}, nil
}

func NewPlayerEvent(data model.PlayerEventCreate, payload Payload) (*model.PlayerEventInfo, error) {
	event, err := New(payload)
	if err != nil {
		return nil, err
	}

	return model.NewPlayerEvent(data, event)
}
