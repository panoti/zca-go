// Package media reads the size of pictures.
package media

import (
	"bytes"
	"encoding/binary"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

// ImageSize returns the width and height of a JPEG, PNG, GIF or WebP picture. ok is false for anything else.
func ImageSize(data []byte) (width, height int, ok bool) {
	if config, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		return config.Width, config.Height, true
	}
	if len(data) < 30 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return 0, 0, false
	}
	number := func(at int) int { return int(binary.LittleEndian.Uint32(data[at:])) }
	switch string(data[12:16]) {
	case "VP8 ":
		return number(26) & 0x3fff, number(26) >> 16 & 0x3fff, true
	case "VP8L":
		return number(21)&0x3fff + 1, number(21)>>14&0x3fff + 1, true
	case "VP8X":
		return number(24)&0xffffff + 1, number(26)>>8 + 1, true
	}
	return 0, 0, false
}
