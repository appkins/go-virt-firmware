package efi

import (
	"encoding/binary"
	"errors"
)

type EfiVar struct {
	Name   string
	Guid   []byte
	Attr   uint32
	Data   []byte
	Count  uint64
	Pkidx  uint64
	Time   uint64
}

type EfiVarList map[string]*EfiVar

func (v *EfiVar) ParseTime(data []byte, offset int) {
	v.Time = binary.LittleEndian.Uint64(data[offset : offset+8])
}

func (v *EfiVar) BytesTime() []byte {
	return make([]byte, 8) // Placeholder for time bytes
}

func (v *EfiVar) Bytes() []byte {
	// Serialize the EfiVar to bytes
	// This is a placeholder implementation
	return append([]byte(v.Name), v.Data...)
}

func (vl EfiVarList) Bytes() []byte {
	var blob []byte
	for _, varItem := range vl {
		blob = append(blob, varItem.Bytes()...)
	}
	return blob
}

func (vl EfiVarList) Get(name string) (*EfiVar, error) {
	if varItem, exists := vl[name]; exists {
		return varItem, nil
	}
	return nil, errors.New("variable not found")
}