package model

import (
	"bytes"
)

type EffectType string

type EffectData struct {
	Id      string
	Name    string
	Type    EffectType
	Payload []byte
}

type EffectInfo struct {
	data EffectData
}

func RestoreEffectInfo(data EffectData) *EffectInfo {
	return &EffectInfo{data: data}
}

func (e *EffectInfo) Clone() *EffectInfo {
	if e == nil {
		return nil
	}

	return &EffectInfo{data: EffectData{
		Id:      e.data.Id,
		Name:    e.data.Name,
		Type:    e.data.Type,
		Payload: bytes.Clone(e.data.Payload),
	}}
}

func (e *EffectInfo) ID() string {
	return e.data.Id
}

func (e *EffectInfo) Name() string {
	return e.data.Name
}

func (e *EffectInfo) Type() EffectType {
	return e.data.Type
}

func (e *EffectInfo) Payload() []byte {
	return e.data.Payload
}
