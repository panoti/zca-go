// SPDX-License-Identifier: Apache-2.0
//
// Ported from https://github.com/kud3n013/mautrix-zalo (pkg/phonesync/crypto.go), itself a port of
// https://github.com/ctdoteam1110/ctdozlite, both Apache 2.0. Changed: only decrypting, with Go's own libraries, and
// without the check of the signature. See THIRD_PARTY.md.

// Package msgsync reads what the phone sends when it is asked for its messages: the encryption of Zalo's module
// "libzproto", and the lists inside.
package msgsync

import (
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"

	"golang.org/x/crypto/chacha20"
	"golang.org/x/crypto/chacha20poly1305"
)

const (
	keyType    = 0x05 // in front of every public key
	version    = 0x01
	sskSize    = 125
	nonceSize  = chacha20poly1305.NonceSize
	sealedSize = nonceSize + chacha20poly1305.Overhead
)

var errDecrypt = errors.New("zalo: the phone's data can't be decrypted")

// NewKey makes a key pair for one sync.
func NewKey() (*ecdh.PrivateKey, error) { return ecdh.X25519().GenerateKey(rand.Reader) }

// PublicKey is the form in which Zalo wants the public half.
func PublicKey(key *ecdh.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(append([]byte{keyType}, key.PublicKey().Bytes()...))
}

// Session is what the messages of one request are encrypted with.
type Session struct {
	id, key []byte
	number  uint64
}

// OpenMetadata decrypts the first part of an answer: the session, and sometimes data already.
//
// The phone's signature is not checked, because it would add nothing: without the phone's private key nobody can make the
// key used here, and nobody has told us before which key is the phone's.
func OpenMetadata(data []byte, identity, ephemeral *ecdh.PrivateKey) (*Session, []byte, error) {
	var id, ssk, sender, sealed []byte
	var formatVersion, number uint64
	err := readFields(data, func(f field) error {
		switch f.number {
		case 1:
			id = f.bytes
		case 2:
			ssk = f.bytes
		case 4:
			sender = f.bytes
		case 5:
			sealed = f.bytes
		case 6:
			formatVersion = f.value
		case 7:
			number = f.value
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	if formatVersion != version || len(ssk) != sskSize || ssk[32] != version {
		return nil, nil, fmt.Errorf("zalo: the phone's data has version %d, which we don't know", formatVersion)
	}
	if len(sender) == 33 && sender[0] == keyType {
		sender = sender[1:]
	}
	own, own2 := identity.PublicKey().Bytes(), ephemeral.PublicKey().Bytes()
	wantID := sha256.Sum256(join(sender, own, own2))
	if string(id) != string(wantID[:]) {
		return nil, nil, errors.New("zalo: the phone's data is for another request")
	}
	salt, senderEphemeral, seed := ssk[:32], ssk[33:65], ssk[65:]

	secrets := sha256.New()
	for _, exchange := range []struct {
		key  *ecdh.PrivateKey
		with []byte
	}{{ephemeral, sender}, {identity, sender}, {ephemeral, senderEphemeral}} {
		public, err := ecdh.X25519().NewPublicKey(exchange.with)
		if err != nil {
			return nil, nil, errDecrypt
		}
		secret, err := exchange.key.ECDH(public)
		if err != nil {
			return nil, nil, errDecrypt
		}
		secrets.Write(secret)
	}
	extra, extra2 := expand(number)
	info := join([]byte{version}, sender, own, own2, senderEphemeral, extra)
	sessionSeed, err := open(secrets.Sum(nil), make([]byte, 32), info, seed, []byte("\x01ZaloTrustedSync"))
	if err != nil {
		return nil, nil, err
	}
	key, err := hkdf.Key(sha256.New, sessionSeed, salt, "ZaloSyncKey", 32)
	if err != nil {
		return nil, nil, err
	}
	session := &Session{id: wantID[:], key: key, number: number}
	plain, err := openWith(key, sealed, join(session.id, extra2, []byte{version}))
	return session, plain, err
}

// OpenMessage decrypts one of the other parts.
func (s *Session) OpenMessage(data []byte) ([]byte, error) {
	if len(data) < 32+sealedSize {
		return nil, errDecrypt
	}
	salt := data[:32]
	extra := binary.LittleEndian.AppendUint64(join(s.id), s.number)
	return open(s.key, salt, []byte("ZaloSyncMsgSecure"), data[32:], join(extra, []byte{version}, salt))
}

// open derives a key and decrypts nonce + ciphertext with it.
func open(secret, salt, info, sealed, extra []byte) ([]byte, error) {
	key, err := hkdf.Key(sha256.New, secret, salt, string(info), 32)
	if err != nil {
		return nil, err
	}
	return openWith(key, sealed, extra)
}

func openWith(key, sealed, extra []byte) ([]byte, error) {
	cipher, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}
	if len(sealed) < sealedSize {
		return nil, errDecrypt
	}
	plain, err := cipher.Open(nil, sealed[:nonceSize], sealed[nonceSize:], extra)
	if err != nil {
		return nil, errDecrypt
	}
	return plain, nil
}

// expand makes two values of 8 bytes from a number, as Rust's ChaCha20Rng::seed_from_u64 does.
func expand(seed uint64) (first, second []byte) {
	var key [chacha20.KeySize]byte
	for i := 0; i < len(key); i += 4 {
		seed = seed*6364136223846793005 + 11634580027462260723
		mixed := uint32(((seed >> 18) ^ seed) >> 27)
		binary.LittleEndian.PutUint32(key[i:], bits.RotateLeft32(mixed, -int(seed>>59)))
	}
	stream, err := chacha20.NewUnauthenticatedCipher(key[:], make([]byte, chacha20.NonceSize))
	if err != nil {
		panic(err) // only for wrong sizes
	}
	out := make([]byte, 16)
	stream.XORKeyStream(out, out)
	return out[:8], out[8:]
}

func join(parts ...[]byte) []byte {
	var all []byte
	for _, part := range parts {
		all = append(all, part...)
	}
	return all
}
