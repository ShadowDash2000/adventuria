package add_items_to_inventory

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

type Payload struct {
	ItemIds []string `json:"item_ids"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("add_items_to_inventory: failed to unmarshal payload: %w", err)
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
		return nil, fmt.Errorf("add_items_to_inventory: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p Payload) clone() Payload {
	return Payload{
		ItemIds: slices.Clone(p.ItemIds),
	}
}

func (p Payload) validate() error {
	if len(p.ItemIds) == 0 {
		return errors.New("add_items_to_inventory: ids is empty")
	}
	return nil
}
