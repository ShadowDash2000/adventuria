package create_default_shop

import (
	"adventuria/internal/adventuria/model"
	"encoding/json"
	"errors"
	"fmt"
)

type Payload struct {
	ItemType        model.ItemType `json:"item_type"`
	Theme           string         `json:"theme"`
	PriceMultiplier float64        `json:"price_multiplier"`
	RefreshPrice    int            `json:"refresh_price"`
	MaxItems        int            `json:"max_items"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("create_default_shop: failed to unmarshal payload: %w", err)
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
		return nil, fmt.Errorf("create_default_shop: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p Payload) clone() Payload {
	return Payload{
		ItemType:        p.ItemType,
		Theme:           p.Theme,
		PriceMultiplier: p.PriceMultiplier,
		RefreshPrice:    p.RefreshPrice,
		MaxItems:        p.MaxItems,
	}
}

func (p Payload) validate() error {
	if p.ItemType == "" {
		return errors.New("create_default_shop: item_type is empty")
	}
	if p.Theme == "" {
		return errors.New("create_default_shop: theme is empty")
	}
	return nil
}
