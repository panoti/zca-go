package wire

import (
	"encoding/json"
	"fmt"
	"regexp"
	"testing"

	"github.com/panoti/zca-go/internal/golden"
)

func TestMatchesZcaJS(t *testing.T) {
	var want struct {
		Secret, Text, Sealed string
		Signatures           []struct {
			Type, Signature string
			Params          map[string]any
		}
		LoginKeys []struct {
			Type             int
			IMEI             string
			FirstLaunchTime  int64
			ZCID             string
			ZCIDExt          string `json:"zcid_ext"`
			Key, Sealed      string
			EncryptionNumber string `json:"enc_ver"`
		}
		Events []struct {
			Encrypt int
			Data    string
			Opened  json.RawMessage
		}
		MessageTypes map[string]int
	}
	golden.Load(t, "wire.json", &want)

	for _, s := range want.Signatures {
		params := map[string]string{}
		for name, value := range s.Params {
			params[name] = fmt.Sprint(value)
		}
		if got := Sign(s.Type, params); got != s.Signature {
			t.Errorf("signature of %s: got %s, want %s", s.Type, got, s.Signature)
		}
	}
	for _, k := range want.LoginKeys {
		got := NewLoginKey(k.Type, k.IMEI, k.FirstLaunchTime, k.ZCIDExt)
		if got.ZCID != k.ZCID || string(got.key) != k.Key {
			t.Errorf("login key: got %s and %s, want %s and %s", got.ZCID, got.key, k.ZCID, k.Key)
		}
		if sealed := got.Seal([]byte(want.Text)); sealed != k.Sealed {
			t.Errorf("sealed with the login key: got %s, want %s", sealed, k.Sealed)
		}
		if text, err := got.Open(k.Sealed); err != nil || string(text) != want.Text {
			t.Errorf("opened with the login key: %q, %v", text, err)
		}
	}
	if got, err := Seal(want.Secret, []byte(want.Text)); err != nil || got != want.Sealed {
		t.Errorf("sealed: got %s, %v, want %s", got, err, want.Sealed)
	}
	if got, err := Open(want.Secret, want.Sealed); err != nil || string(got) != want.Text {
		t.Errorf("opened: got %q, %v", got, err)
	}
	for _, e := range want.Events {
		got, err := OpenEvent(Event{Data: e.Data, Encrypt: &e.Encrypt}, want.Secret)
		if err != nil {
			t.Errorf("event %d: %v", e.Encrypt, err)
			continue
		}
		if e.Encrypt == 0 {
			// zca-js rounds large ids in events that are not encrypted. We keep them (docs/PORTING.md).
			e.Opened = json.RawMessage(e.Data)
		}
		for _, difference := range golden.DiffLoose(e.Opened, json.RawMessage(got)) {
			t.Errorf("event %d %s", e.Encrypt, difference)
		}
	}
	for name, number := range want.MessageTypes {
		if got := ClientMessageType(name); got != number {
			t.Errorf("type of %s: got %d, want %d", name, got, number)
		}
	}
}

func TestBrokenDataIsAnError(t *testing.T) {
	const key = "MDEyMzQ1Njc4OWFiY2RlZg=="
	for _, data := range []string{"", "!", "YWJj", "%zz", "MDEyMzQ1Njc4OWFiY2RlZg=="} {
		if _, err := Open(key, data); err == nil {
			t.Errorf("Open(%q) gave no error", data)
		}
		for kind := -1; kind <= 4; kind++ {
			if kind == 0 {
				continue
			}
			if _, err := OpenEvent(Event{Data: data, Encrypt: &kind}, key); err == nil {
				t.Errorf("OpenEvent(%q, %d) gave no error", data, kind)
			}
		}
	}
	if _, err := Open("short", "YWJj"); err == nil {
		t.Error("a bad key gave no error")
	}
	if _, _, err := UnpackFrame([]byte{1, 2, 3}); err == nil {
		t.Error("a short frame gave no error")
	}
}

func TestFrame(t *testing.T) {
	frame, err := PackFrame(Header{1, 510, 1}, map[string]string{"a": "<&>"})
	if err != nil {
		t.Fatal(err)
	}
	h, body, err := UnpackFrame(frame)
	if err != nil || h != (Header{1, 510, 1}) || string(body) != `{"a":"<&>"}` {
		t.Errorf("got %v %s %v", h, body, err)
	}
}

func TestRandomParts(t *testing.T) {
	imei := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}-[0-9a-f]{32}$`)
	ext := regexp.MustCompile(`^[0-9a-f]{6,12}$`)
	for range 100 {
		if got := NewIMEI("agent"); !imei.MatchString(got) {
			t.Fatalf("device id %s", got)
		}
		if got := NewZCIDExt(); !ext.MatchString(got) {
			t.Fatalf("zcid_ext %s", got)
		}
	}
}

func TestDecodeJSONKeepsTheRest(t *testing.T) {
	var got struct {
		A string
		B int
	}
	if err := DecodeJSON([]byte(`{"a":{"odd":1},"b":2}`), &got); err != nil || got.B != 2 {
		t.Errorf("got %+v, %v", got, err)
	}
	if err := DecodeJSON([]byte(`{"a":`), &got); err == nil {
		t.Error("broken JSON gave no error")
	}
}
