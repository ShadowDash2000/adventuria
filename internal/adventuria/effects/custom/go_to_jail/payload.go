package go_to_jail

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Payload struct {
	UseType UseType `json:"use_type"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("go_to_jail: failed to unmarshal payload: %w", err)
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
		return nil, fmt.Errorf("go_to_jail: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p *Payload) clone() Payload {
	return Payload{
		UseType: p.UseType,
	}
}

func (p *Payload) validate() error {
	if !p.UseType.IsValid() {
		return errors.New("go_to_jail: invalid use_type")
	}
	return nil
}
