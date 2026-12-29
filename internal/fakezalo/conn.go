package fakezalo

import (
	"bytes"
	"compress/zlib"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"net/url"

	"github.com/coder/websocket"

	"github.com/panoti/zca-go/internal/wire"
)

func (c *Conn) send(h wire.Header, body any) {
	frame, err := wire.PackFrame(h, body)
	if err != nil {
		c.s.t.Errorf("frame: %v", err)
		return
	}
	_ = c.ws.Write(c.s.t.Context(), websocket.MessageBinary, frame)
}

// Send sends an event with one of Zalo's four kinds of encryption.
func (c *Conn) Send(cmd uint16, subCmd byte, encrypt int, event any) {
	text, err := json.Marshal(event)
	if err != nil {
		c.s.t.Errorf("event: %v", err)
		return
	}
	c.send(wire.Header{Version: 1, Cmd: cmd, SubCmd: subCmd}, map[string]any{"encrypt": encrypt, "data": sealEvent(text, encrypt)})
}

// SendRaw sends any frame.
func (c *Conn) SendRaw(cmd uint16, subCmd byte, body any) {
	c.send(wire.Header{Version: 1, Cmd: cmd, SubCmd: subCmd}, body)
}

// Close ends the connection with a code.
func (c *Conn) Close(code int, reason string) { _ = c.ws.Close(websocket.StatusCode(code), reason) }

// Break cuts the connection without a goodbye.
func (c *Conn) Break() { _ = c.ws.CloseNow() }

func sealEvent(text []byte, encrypt int) string {
	if encrypt == 0 {
		return string(text)
	}
	if encrypt != 3 {
		var packed bytes.Buffer
		writer := zlib.NewWriter(&packed)
		_, _ = writer.Write(text)
		_ = writer.Close()
		text = packed.Bytes()
	}
	if encrypt == 1 {
		return base64.StdEncoding.EncodeToString(text)
	}
	key, _ := base64.StdEncoding.DecodeString(EventKey)
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	gcm, err := cipher.NewGCMWithNonceSize(block, 16)
	if err != nil {
		panic(err)
	}
	iv, extra := bytes.Repeat([]byte{1}, 16), bytes.Repeat([]byte{2}, 16)
	return url.QueryEscape(base64.StdEncoding.EncodeToString(gcm.Seal(append(bytes.Clone(iv), extra...), iv, text, extra)))
}
