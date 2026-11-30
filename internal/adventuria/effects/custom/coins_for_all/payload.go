package coins_for_all

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Payload struct {
	CoinsForPlayer int `json:"coins_for_player"`
	CoinsForOther  int `json:"coins_for_other"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("coins_for_all: failed to unmarshal payload: %w", err)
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
		return nil, fmt.Errorf("coins_for_all: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p *Payload) clone() Payload {
	return Payload{
		CoinsForPlayer: p.CoinsForPlayer,
		CoinsForOther:  p.CoinsForOther,
	}
}

func (p *Payload) validate() error {
	if p.CoinsForPlayer <= 0 {
		return errors.New("coins_for_all: coins_for_player must be greater than 0")
	}
	if p.CoinsForOther <= 0 {
		return errors.New("coins_for_all: coins_for_other must be greater than 0")
	}
	return nil
}
