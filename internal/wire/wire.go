// Package wire is how Zalo packs what goes over the network: signatures, encryption, live events and frames.
package wire

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"slices"
	"strings"
)

// loginSeed is a constant of Zalo Web.
const loginSeed = "3FC4F0D2AB50057BCE0D90D9187A22B1"

// maxUnpacked keeps a broken or hostile event from filling the memory.
const maxUnpacked = 256 << 20

var errCipher = errors.New("zalo: data can't be decrypted")

// Sign returns the signkey of a request.
func Sign(kind string, params map[string]string) string {
	text := "zsecure" + kind
	for _, name := range slices.Sorted(maps.Keys(params)) {
		text += params[name]
	}
	return hashHex(text)
}

func hashHex(text string) string {
	sum := md5.Sum([]byte(text))
	return hex.EncodeToString(sum[:])
}

// NewIMEI makes up a device id the way Zalo Web does.
func NewIMEI(userAgent string) string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x-%s", b[:4], b[4:6], b[6:8], b[8:10], b[10:], hashHex(userAgent))
}

// LoginKey is the encryption of the login request, before there is a session key.
type LoginKey struct {
	// ZCID and ZCIDExt go into the request, so that Zalo can work out the key.
	ZCID, ZCIDExt string
	key           []byte
}

// NewZCIDExt returns the random part of a LoginKey.
func NewZCIDExt() string {
	b := make([]byte, 7)
	rand.Read(b)
	return hex.EncodeToString(b[1:])[:6+int(b[0])%7]
}

// NewLoginKey makes the key for one login.
func NewLoginKey(apiType int, imei string, now int64, zcidExt string) *LoginKey {
	sealed := encryptCBC([]byte(loginSeed), fmt.Appendf(nil, "%d,%s,%d", apiType, imei, now))
	return DeriveLoginKey(strings.ToUpper(hex.EncodeToString(sealed)), zcidExt)
}

// DeriveLoginKey works out the key from the two values in the request.
func DeriveLoginKey(zcid, zcidExt string) *LoginKey {
	pick := func(text string, start, count int) []byte {
		var picked []byte
		for i := start; i < len(text) && len(picked) < count; i += 2 {
			picked = append(picked, text[i])
		}
		return picked
	}
	odd := pick(zcid, 1, len(zcid))
	slices.Reverse(odd)
	key := slices.Concat(pick(strings.ToUpper(hashHex(zcidExt)), 0, 8), pick(zcid, 0, 12), odd[:min(12, len(odd))])
	return &LoginKey{ZCID: zcid, ZCIDExt: zcidExt, key: key}
}

// Seal encrypts the login parameters.
func (k *LoginKey) Seal(text []byte) string {
	return base64.StdEncoding.EncodeToString(encryptCBC(k.key, text))
}

// Open decrypts the answer to a login.
func (k *LoginKey) Open(data string) ([]byte, error) { return openCBC(k.key, data) }

// Seal encrypts the parameters of a call with the session key.
func Seal(secret string, text []byte) (string, error) {
	key, err := decodeKey(secret)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(encryptCBC(key, text)), nil
}

// Open decrypts the answer to a call with the session key.
func Open(secret, data string) ([]byte, error) {
	key, err := decodeKey(secret)
	if err != nil {
		return nil, err
	}
	return openCBC(key, data)
}

func decodeKey(secret string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(secret)
	if err != nil {
		return nil, errors.New("zalo: session key is not base64")
	}
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, fmt.Errorf("zalo: session key has %d bytes", len(key))
	}
	return key, nil
}

// encryptCBC is AES-CBC with a zero IV and PKCS #7 padding. The key length is checked by the callers.
func encryptCBC(key, text []byte) []byte {
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	pad := aes.BlockSize - len(text)%aes.BlockSize
	sealed := append(bytes.Clone(text), bytes.Repeat([]byte{byte(pad)}, pad)...)
	cipher.NewCBCEncrypter(block, make([]byte, aes.BlockSize)).CryptBlocks(sealed, sealed)
	return sealed
}

func openCBC(key []byte, data string) ([]byte, error) {
	sealed, err := decodeBase64(data)
	if err != nil || len(sealed) == 0 || len(sealed)%aes.BlockSize != 0 {
		return nil, errCipher
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errCipher
	}
	cipher.NewCBCDecrypter(block, make([]byte, aes.BlockSize)).CryptBlocks(sealed, sealed)
	pad := int(sealed[len(sealed)-1])
	if pad == 0 || pad > aes.BlockSize || !bytes.Equal(sealed[len(sealed)-pad:], bytes.Repeat([]byte{byte(pad)}, pad)) {
		return nil, errCipher
	}
	return sealed[:len(sealed)-pad], nil
}

// decodeBase64 reads base64 that may be URL-escaped.
func decodeBase64(data string) ([]byte, error) {
	if strings.Contains(data, "%") {
		plain, err := url.PathUnescape(data)
		if err != nil {
			return nil, err
		}
		data = plain
	}
	return base64.RawStdEncoding.DecodeString(strings.TrimRight(data, "="))
}

// Event is the body of a frame from the live connection.
type Event struct {
	Key     string `json:"key"`
	Data    string `json:"data"`
	Encrypt *int   `json:"encrypt"`
}

// OpenEvent decrypts and unpacks a live event. encrypt: 0 is plain, 1 packed, 2 encrypted and packed, 3 encrypted.
func OpenEvent(event Event, key string) ([]byte, error) {
	if event.Encrypt == nil {
		return nil, errors.New("zalo: event without its kind of encryption")
	}
	kind := *event.Encrypt
	if kind == 0 {
		return []byte(event.Data), nil
	}
	if kind < 0 || kind > 3 {
		return nil, fmt.Errorf("zalo: unknown event encryption %d", kind)
	}
	data, err := decodeBase64(event.Data)
	if err != nil {
		return nil, errCipher
	}
	if kind != 1 {
		if data, err = openGCM(key, data); err != nil {
			return nil, err
		}
	}
	if kind == 3 {
		return data, nil
	}
	return unpack(data)
}

// openGCM opens 16 bytes of IV, 16 bytes of additional data, then the text and its tag.
func openGCM(key string, data []byte) ([]byte, error) {
	raw, err := decodeKey(key)
	if err != nil {
		return nil, errors.New("zalo: encrypted event before its key")
	}
	if len(data) < 48 {
		return nil, errCipher
	}
	block, err := aes.NewCipher(raw)
	if err != nil {
		return nil, errCipher
	}
	gcm, err := cipher.NewGCMWithNonceSize(block, 16)
	if err != nil {
		return nil, errCipher
	}
	text, err := gcm.Open(nil, data[:16], data[32:], data[16:32])
	if err != nil {
		return nil, errCipher
	}
	return text, nil
}

// unpack reads zlib or gzip, as the library used by zca-js does.
func unpack(data []byte) ([]byte, error) {
	var reader io.ReadCloser
	var err error
	if bytes.HasPrefix(data, []byte{0x1f, 0x8b}) {
		reader, err = gzip.NewReader(bytes.NewReader(data))
	} else {
		reader, err = zlib.NewReader(bytes.NewReader(data))
	}
	if err != nil {
		return nil, fmt.Errorf("zalo: event can't be unpacked: %w", err)
	}
	defer reader.Close()
	text, err := io.ReadAll(io.LimitReader(reader, maxUnpacked+1))
	if err != nil {
		return nil, fmt.Errorf("zalo: event can't be unpacked: %w", err)
	}
	if len(text) > maxUnpacked {
		return nil, errors.New("zalo: event is too large")
	}
	return text, nil
}

// Header is the start of a frame.
type Header struct {
	Version byte
	Cmd     uint16
	SubCmd  byte
}

// PackFrame builds a frame of the live connection.
func PackFrame(h Header, body any) ([]byte, error) {
	data, err := EncodeJSON(body)
	if err != nil {
		return nil, err
	}
	frame := binary.LittleEndian.AppendUint16([]byte{h.Version}, h.Cmd)
	return append(append(frame, h.SubCmd), data...), nil
}

// UnpackFrame splits a frame of the live connection.
func UnpackFrame(frame []byte) (Header, []byte, error) {
	if len(frame) < 4 {
		return Header{}, nil, errors.New("zalo: frame is too short")
	}
	return Header{Version: frame[0], Cmd: binary.LittleEndian.Uint16(frame[1:3]), SubCmd: frame[3]}, frame[4:], nil
}

// EncodeJSON writes JSON as JavaScript does: <, > and & stay as they are.
func EncodeJSON(value any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buffer.Bytes(), "\n"), nil
}

// DecodeJSON reads JSON from Zalo. A field with an unexpected type stays empty and is not an error: Zalo is not strict
// about types, and one odd field must not cost a whole message.
func DecodeJSON(data []byte, value any) error {
	err := json.Unmarshal(data, value)
	var wrongType *json.UnmarshalTypeError
	if errors.As(err, &wrongType) && wrongType.Field != "" {
		return nil
	}
	return err
}

// ClientMessageType is the number of a message type, as used in replies.
func ClientMessageType(msgType string) int {
	switch msgType {
	case "chat.voice":
		return 31
	case "chat.photo":
		return 32
	case "chat.sticker":
		return 36
	case "chat.doodle":
		return 37
	case "chat.recommended", "chat.link":
		return 38
	case "chat.location.new":
		return 43
	case "chat.video.msg":
		return 44
	case "share.file":
		return 46
	case "chat.gif":
		return 49
	}
	return 1
}
