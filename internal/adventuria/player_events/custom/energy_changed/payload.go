package energy_changed

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Payload struct {
	Amount *int   `json:"amount"`
	Source Source `json:"source,omitempty"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("energy_changed: failed to unmarshal payload: %w", err)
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
		return nil, fmt.Errorf("energy_changed: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p Payload) clone() Payload {
	var amount *int
	if p.Amount != nil {
		amount = new(*p.Amount)
	}

	return Payload{
		Amount: amount,
		Source: p.Source,
	}
}

func (p Payload) validate() error {
	if p.Amount == nil {
		return errors.New("energy_change: amount is empty")
	}
	return nil
}
