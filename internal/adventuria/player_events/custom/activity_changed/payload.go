package activity_changed

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Payload struct {
	NameFrom string `json:"name_from"`
	NameTo   string `json:"name_to"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("activity_changed: failed to unmarshal payload: %w", err)
	}

	err = payload.validate()
	if err != nil {
		return Payload{}, err
	}

	return payload, nil
}

func (p Payload) Marshal() ([]byte, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("activity_changed: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p Payload) clone() Payload {
	return Payload{
		NameFrom: p.NameFrom,
		NameTo:   p.NameTo,
	}
}

func (p Payload) validate() error {
	if p.NameFrom == "" {
		return errors.New("activity_changed: name_from is empty")
	}
	if p.NameTo == "" {
		return errors.New("activity_changed: name_to is empty")
	}
	return nil
}
