package energy_changed

import (
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/player_events"
)

var _ model.PlayerEvent = (*EnergyChanged)(nil)

const Type model.PlayerEventType = "energy_changed"

type EnergyChanged struct {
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

func New(payload Payload) (*EnergyChanged, error) {
	payload = payload.clone()

	err := payload.validate()
	if err != nil {
		return nil, err
	}

	encoded, err := payload.Marshal()
	if err != nil {
		return nil, err
	}

	return &EnergyChanged{
		PlayerEventBase: player_events.NewPlayerEventBase(Type, encoded),
		payload:         payload,
	}, nil
}

func NewFromJSON(data []byte) (*EnergyChanged, error) {
	payload, err := NewPayloadFromJSON(data)
	if err != nil {
		return nil, err
	}

	return &EnergyChanged{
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
