package change_dices

import (
	"adventuria/internal/adventuria/model"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

type Payload struct {
	DiceTypes []model.DiceType `json:"dices"`
	dices     []model.Dice
}

func NewPayloadFromJSON(data []byte) (Payload, error) {
	var payload Payload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return Payload{}, fmt.Errorf("change_dices: failed to unmarshal payload: %w", err)
	}

	err = payload.validate()
	if err != nil {
		return Payload{}, err
	}

	err = payload.build()
	if err != nil {
		return Payload{}, err
	}

	return payload, nil
}

func (p *Payload) Marshal() ([]byte, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("change_dices: failed to marshal payload: %w", err)
	}

	return b, nil
}

func (p *Payload) clone() Payload {
	if p == nil {
		return Payload{}
	}

	return Payload{
		DiceTypes: slices.Clone(p.DiceTypes),
	}
}

func (p *Payload) validate() error {
	if len(p.DiceTypes) == 0 {
		return errors.New("change_dices: dices is empty")
	}
	return nil
}

func (p *Payload) build() error {
	dices := make([]model.Dice, len(p.DiceTypes))
	for i, diceType := range p.DiceTypes {
		dice, ok := model.GetDice(diceType)
		if !ok {
			return errors.New("change_dices: unknown dice type")
		}
		dices[i] = dice
	}
	p.dices = dices

	return nil
}

func (p *Payload) Dices() []model.Dice {
	return slices.Clone(p.dices)
}
