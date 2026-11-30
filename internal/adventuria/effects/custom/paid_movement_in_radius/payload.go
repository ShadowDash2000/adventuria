package paid_movement_in_radius

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Payload struct {
	Radius int `json:"radius"`
	Price  int `json:"price"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("paid_movement_in_radius: failed to unmarshal payload: %w", err)
	}

	err = payload.validate()
	if err != nil {
		return Payload{}, err
	}

	return payload, nil
}

func (p *Payload) Marshal() ([]byte, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("paid_movement_in_radius: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p *Payload) clone() Payload {
	return Payload{
		Radius: p.Radius,
		Price:  p.Price,
	}
}

func (p *Payload) validate() error {
	if p.Radius <= 0 {
		return errors.New("paid_movement_in_radius: radius must be greater than 0")
	}
	if p.Price < 0 {
		return errors.New("paid_movement_in_radius: price must be positive")
	}
	return nil
}
