package model

import (
	"testing"
)

func TestPin(t *testing.T) {
	const sealed = "81dc9bdb52d04dc20036dbd8313ed055"
	if EncryptPin("1234") != sealed || !ValidatePin(sealed, "1234") || ValidatePin(sealed, "5678") {
		t.Error("the PIN is not encrypted as in zca-js")
	}
}

func TestColor(t *testing.T) {
	for text, want := range map[string]Color{"#00FF00": -16711936, "00ff00": -16711936, "#7f000001": 0x7f000001} {
		if got, err := ParseColor(text); got != want || err != nil {
			t.Errorf("%s: %d, %v", text, got, err)
		}
	}
	if _, err := ParseColor("red"); err == nil {
		t.Error("red was accepted")
	}
	if got := Color(-16711936).String(); got != "#00ff00" {
		t.Error(got)
	}
}
