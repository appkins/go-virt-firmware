package efi

import (
	"unicode/utf16"
)

// FromUcs16 converts a UCS-16 encoded byte slice to a Go string.
func FromUcs16(data []byte) string {
	if len(data)%2 != 0 {
		return ""
	}
	ucs := make([]uint16, len(data)/2)
	for i := 0; i < len(data); i += 2 {
		ucs[i/2] = uint16(data[i]) | uint16(data[i+1])<<8
	}
	return string(utf16.Decode(ucs))
}

// ToUcs16 converts a Go string to a UCS-16 encoded byte slice.
func ToUcs16(s string) []byte {
	ucs := utf16.Encode([]rune(s))
	data := make([]byte, len(ucs)*2)
	for i, v := range ucs {
		data[i*2] = byte(v)
		data[i*2+1] = byte(v >> 8)
	}
	return data
}