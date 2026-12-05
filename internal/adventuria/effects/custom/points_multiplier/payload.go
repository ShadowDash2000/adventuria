package points_multiplier

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Payload struct {
	MultiplierPercent int `json:"multiplier_percent"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("points_multiplier: failed to unmarshal payload: %w", err)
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
		return nil, fmt.Errorf("points_multiplier: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p Payload) clone() Payload {
	return Payload{
		MultiplierPercent: p.MultiplierPercent,
	}
}

func (p Payload) validate() error {
	if p.MultiplierPercent < 0 {
		return errors.New("points_multiplier: multiplier must be positive")
	}
	return nil
}
