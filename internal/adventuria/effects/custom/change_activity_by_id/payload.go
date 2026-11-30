package change_activity_by_id

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Payload struct {
	ActivityId string `json:"activity_id"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("change_activity_by_id: failed to unmarshal payload: %w", err)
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
		return nil, fmt.Errorf("change_activity_by_id: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p Payload) clone() Payload {
	return Payload{
		ActivityId: p.ActivityId,
	}
}

func (p Payload) validate() error {
	if p.ActivityId == "" {
		return errors.New("change_activity_by_id: activity_id is empty")
	}
	return nil
}
