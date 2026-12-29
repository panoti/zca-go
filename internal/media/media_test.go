package media

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"testing"
)

func TestImageSize(t *testing.T) {
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewGray(image.Rect(0, 0, 7, 5))); err != nil {
		t.Fatal(err)
	}
	webp := func(text string) []byte {
		data, err := base64.StdEncoding.DecodeString(text)
		if err != nil {
			t.Fatal(err)
		}
		return append(data, make([]byte, 30)...)
	}
	for name, test := range map[string]struct {
		data          []byte
		width, height int
	}{
		"png":      {picture.Bytes(), 7, 5},
		"lossy":    {webp("UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA"), 1, 1},
		"lossless": {webp("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA=="), 1, 1},
		"extended": {append([]byte("RIFF\x00\x00\x00\x00WEBPVP8X\x0a\x00\x00\x00\x00\x00\x00\x00"), 0x1f, 0x03, 0, 0x57, 0x02, 0), 800, 600},
		"other":    {[]byte("not a picture"), 0, 0},
	} {
		width, height, ok := ImageSize(test.data)
		if width != test.width || height != test.height || ok != (test.width > 0) {
			t.Errorf("%s: %d x %d, %v", name, width, height, ok)
		}
	}
}
