package energy_refill

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Payload struct {
	PartialRefillAmount                 int `json:"partial_refill_amount"`
	BaseRefillPricePerEnergy            int `json:"base_refill_price_per_energy"`
	PartialRefillPriceMultiplierPercent int `json:"partial_refill_price_multiplier_percent"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("energy_refill: failed to unmarshal payload: %w", err)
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
		return nil, fmt.Errorf("energy_refill: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p Payload) clone() Payload {
	return Payload{
		PartialRefillAmount:                 p.PartialRefillAmount,
		BaseRefillPricePerEnergy:            p.BaseRefillPricePerEnergy,
		PartialRefillPriceMultiplierPercent: p.PartialRefillPriceMultiplierPercent,
	}
}

func (p Payload) validate() error {
	if p.PartialRefillAmount <= 0 {
		return errors.New("energy_refill: partial_refill_amount must be greater than 0")
	}
	if p.BaseRefillPricePerEnergy < 0 {
		return errors.New("energy_refill: base_refill_price_per_energy must be positive")
	}
	if p.PartialRefillPriceMultiplierPercent < 0 {
		return errors.New("energy_refill: partial_refill_price_multiplier_percent must be positive")
	}
	return nil
}
