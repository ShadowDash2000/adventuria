package teleport_to_closest_cell_by_type

import (
	"adventuria/internal/adventuria/cells"
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"encoding/json"
	"fmt"
)

type Payload struct {
	CellType model.CellType `json:"cell_type"`
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("teleport_to_closest_cell_by_type: failed to unmarshal payload: %w", err)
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
		return nil, fmt.Errorf("teleport_to_closest_cell_by_type: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p *Payload) clone() Payload {
	return Payload{
		CellType: p.CellType,
	}
}

func (p *Payload) validate() error {
	_, ok := cells.Get(p.CellType)
	if !ok {
		return fmt.Errorf("teleport_to_closest_cell_by_type: %w: %s", errs.ErrUnknownCellType, p.CellType)
	}
	return nil
}
