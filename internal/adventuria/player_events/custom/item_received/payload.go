package item_received

import (
	"adventuria/internal/adventuria/model"
	"encoding/json"
	"errors"
	"fmt"
)

type Payload struct {
	ItemId   string         `json:"item_id"`
	ItemName string         `json:"item_name"`
	ItemType model.ItemType `json:"item_type"`
	Source   Source         `json:"source,omitempty"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("item_received: failed to unmarshal payload: %w", err)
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
		return nil, fmt.Errorf("item_received: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p Payload) clone() Payload {
	return Payload{
		ItemId:   p.ItemId,
		ItemName: p.ItemName,
		ItemType: p.ItemType,
		Source:   p.Source,
	}
}

func (p Payload) validate() error {
	if p.ItemId == "" {
		return errors.New("item_received: item id is empty")
	}
	if p.ItemName == "" {
		return errors.New("item_received: item name is empty")
	}
	if p.ItemType == "" {
		return errors.New("item_received: item type is empty")
	}
	return nil
}
