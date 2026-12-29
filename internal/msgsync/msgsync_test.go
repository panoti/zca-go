package msgsync

import (
	"crypto/ecdh"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

type recordedKey struct{ Public, Private []byte }

func (k recordedKey) key(t *testing.T) *ecdh.PrivateKey {
	t.Helper()
	key, err := ecdh.X25519().NewPrivateKey(k.Private)
	if err != nil {
		t.Fatal(err)
	}
	if PublicKey(key) != base64.StdEncoding.EncodeToString(k.Public) {
		t.Fatal("the public key differs from Zalo's")
	}
	return key
}

// The recordings are made with Zalo's own module, by upstream/record_sync.mjs.
func TestDecrypt(t *testing.T) {
	data, err := os.ReadFile("../../upstream/golden/msgsync.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Title               string
		Identity, Ephemeral recordedKey
		Metadata            []byte
		Plaintext           string
		Messages            []struct {
			Text               string
			Compressed, Cipher []byte
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil || len(cases) == 0 {
		t.Fatal("no recordings", err)
	}
	for _, c := range cases {
		t.Run(c.Title, func(t *testing.T) {
			identity, ephemeral := c.Identity.key(t), c.Ephemeral.key(t)
			session, plain, err := OpenMetadata(c.Metadata, identity, ephemeral)
			if err != nil || string(plain) != c.Plaintext {
				t.Fatalf("got %q, %v", plain, err)
			}
			for _, m := range c.Messages {
				packed, err := session.OpenMessage(m.Cipher)
				if err != nil || string(packed) != string(m.Compressed) {
					t.Fatalf("message: %v", err)
				}
				text, err := Unpack(packed)
				if err != nil || string(text) != m.Text {
					t.Errorf("unpacked %d bytes, %v", len(text), err)
				}
				m.Cipher[40] ^= 1
				if _, err := session.OpenMessage(m.Cipher); err == nil {
					t.Error("changed data was accepted")
				}
			}
			if _, _, err := OpenMetadata(c.Metadata, ephemeral, identity); err == nil {
				t.Error("the wrong keys were accepted")
			}
			for i := range len(c.Metadata) {
				if _, _, err := OpenMetadata(c.Metadata[:i], identity, ephemeral); err == nil {
					t.Fatalf("%d of %d bytes were accepted", i, len(c.Metadata))
				}
			}
		})
	}
}

// The pretend phone of the other tests must be like the real one, which TestDecrypt has shown for the reading side.
func TestSealAnswer(t *testing.T) {
	identity, _ := NewKey()
	ephemeral, _ := NewKey()
	metadata, sealed, err := SealAnswer(PublicKey(identity), PublicKey(ephemeral), []byte("first"), []byte("second"))
	if err != nil {
		t.Fatal(err)
	}
	session, first, err := OpenMetadata(metadata, identity, ephemeral)
	if err != nil || string(first) != "first" {
		t.Fatalf("got %q, %v", first, err)
	}
	if second, err := session.OpenMessage(sealed[0]); err != nil || string(second) != "second" {
		t.Errorf("got %q, %v", second, err)
	}
}

func num(field int, value uint64) string {
	return string(binary.AppendUvarint(binary.AppendUvarint(nil, uint64(field)<<3), value))
}

func str(field int, value string) string {
	return string(binary.AppendUvarint(binary.AppendUvarint(nil, uint64(field)<<3|2), uint64(len(value)))) + value
}

func TestLists(t *testing.T) {
	chats := num(1, 1) + str(2, str(1, "A")+num(2, 1)+num(4, 1750000000000)+num(5, 999000000000000123)) +
		str(2, str(1, "B")+num(2, 2)+num(3, 1)+num(6, 77)+num(99, 5)+str(98, "new"))
	got, err := ReadConversations([]byte(chats))
	want := []Conversation{
		{ID: "A", LastTS: "1750000000000", LastMsgID: "999000000000000123"},
		{ID: "B", IsGroup: true, RespondedByMe: true, LastCliMsgID: "77"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v", got, err)
	}
	if got[0].Partition() != "oneone/A" || got[1].Partition() != "group/B" {
		t.Error("partitions are wrong")
	}

	message := str(1, "S") + num(2, 7) + num(3, 5) + num(4, 1) + num(5, 1750000000001) + num(6, 8) + str(7, "chào") +
		str(8, str(1, str(5, "ảnh")+str(6, "https://example.com/a.jpg"))+str(2, str(1, "-1")+num(2, 3)+num(3, 4))+
			str(4, str(2, "O")+num(3, 9)+str(4, "An")+num(6, 6)+str(7, "cũ"))+num(6, 60))
	messages, err := ReadMessages([]byte(str(2, str(1, "group/B")+str(2, message)) + str(2, str(1, "group/B")+str(2, num(6, 9)))))
	if err != nil || len(messages["group/B"]) != 2 {
		t.Fatalf("got %+v, %v", messages, err)
	}
	wantMessage := Message{
		SenderID: "S", CliMsgID: "7", Status: 5, Type: 1, TS: "1750000000001", MsgID: "8", Content: "chào",
		Meta: Meta{
			Attachments: []Attachment{{Title: "ảnh", Href: "https://example.com/a.jpg"}},
			Mentions:    []Mention{{UID: "-1", Pos: 3, Len: 4}},
			Quote:       &Quote{OwnerID: "O", TS: "9", FromName: "An", MsgID: "6", Text: "cũ"},
			TTL:         60,
		},
	}
	if m := messages["group/B"][0]; !reflect.DeepEqual(m, wantMessage) {
		t.Errorf("got %+v", m)
	}
	for i := 1; i < len(message); i++ {
		_, _ = readMessage([]byte(message[:i])) // must not panic
	}
}

func TestParts(t *testing.T) {
	parts, err := Parts([]byte("\x02\x00\x00\x00ab\x00\x00\x00\x00\x01\x00\x00\x00c"))
	if err != nil || len(parts) != 3 || string(parts[0]) != "ab" || string(parts[2]) != "c" {
		t.Errorf("got %q, %v", parts, err)
	}
	for _, bad := range []string{"\x03\x00\x00\x00ab", "\xff\xff\xff\xff", strings.Repeat("\xff", 9)} {
		if _, err := Parts([]byte(bad)); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if _, err := Unpack([]byte("not packed")); err == nil {
		t.Error("nonsense was unpacked")
	}
}
