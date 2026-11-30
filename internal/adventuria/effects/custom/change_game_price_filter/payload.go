package change_game_price_filter

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Payload struct {
	Price     int       `json:"price"`
	PriceType PriceType `json:"price_type"`
	UseType   UseType   `json:"use_type"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("change_game_price_filter: failed to unmarshal payload: %w", err)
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
		return nil, fmt.Errorf("change_game_price_filter: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p *Payload) clone() Payload {
	return Payload{
		Price:     p.Price,
		PriceType: p.PriceType,
		UseType:   p.UseType,
	}
}

func (p *Payload) validate() error {
	if !p.PriceType.IsValid() {
		return errors.New("change_game_price_filter: invalid price_type")
	}
	if !p.UseType.IsValid() {
		return errors.New("change_game_price_filter: invalid use_type")
	}
	return nil
}
