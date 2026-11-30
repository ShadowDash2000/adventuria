package discount_price_divide

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Payload struct {
	Divider int `json:"divider"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("discount_price_divide: failed to unmarshal payload: %w", err)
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
		return nil, fmt.Errorf("discount_price_divide: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p *Payload) clone() Payload {
	return Payload{
		Divider: p.Divider,
	}
}

func (p *Payload) validate() error {
	if p.Divider <= 0 {
		return errors.New("discount_price_divide: divider must be greater than 0")
	}
	return nil
}
