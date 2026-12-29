// SPDX-License-Identifier: Apache-2.0

package msgsync

import (
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"

	"golang.org/x/crypto/chacha20poly1305"
)

// SealAnswer is the other side, for tests: it encrypts as the phone does, for the two public keys of a request. It returns
// the metadata, with first in it, and the messages. What OpenMetadata doesn't check, the signature, is missing.
func SealAnswer(identity, ephemeral string, first []byte, messages ...[]byte) (metadata []byte, sealed [][]byte, err error) {
	var public [2]*ecdh.PublicKey
	for i, text := range []string{identity, ephemeral} {
		raw, err := base64.StdEncoding.DecodeString(text)
		if err != nil || len(raw) != 33 {
			return nil, nil, errDecrypt
		}
		if public[i], err = ecdh.X25519().NewPublicKey(raw[1:]); err != nil {
			return nil, nil, err
		}
	}
	phone, _ := NewKey()
	once, _ := NewKey()
	secrets := sha256.New()
	for _, exchange := range []struct {
		key  *ecdh.PrivateKey
		with *ecdh.PublicKey
	}{{phone, public[1]}, {phone, public[0]}, {once, public[1]}} {
		secret, err := exchange.key.ECDH(exchange.with)
		if err != nil {
			return nil, nil, err
		}
		secrets.Write(secret)
	}
	const number = 12345678901234567890
	extra, extra2 := expand(number)
	sender, onceKey := phone.PublicKey().Bytes(), once.PublicKey().Bytes()
	own, own2 := public[0].Bytes(), public[1].Bytes()
	salt, seed := []byte(rand.Text() + rand.Text())[:32], []byte("made-up seed")[:12]
	seed = append(seed, make([]byte, 20)...)
	info := join([]byte{version}, sender, own, own2, onceKey, extra)
	sealedSeed := seal(secrets.Sum(nil), make([]byte, 32), info, seed, []byte("\x01ZaloTrustedSync"))
	key, err := hkdf.Key(sha256.New, seed, salt, "ZaloSyncKey", 32)
	if err != nil {
		return nil, nil, err
	}
	id := sha256.Sum256(join(sender, own, own2))
	bytesField := func(number uint64, data []byte) []byte {
		return append(binary.AppendUvarint(binary.AppendUvarint(nil, number<<3|2), uint64(len(data))), data...)
	}
	metadata = join(bytesField(1, id[:]), bytesField(2, join(salt, []byte{version}, onceKey, sealedSeed)),
		bytesField(4, append([]byte{keyType}, sender...)), bytesField(5, sealWith(key, first, join(id[:], extra2, []byte{version}))),
		[]byte{6 << 3, version}, binary.AppendUvarint([]byte{7 << 3}, number))
	for _, message := range messages {
		salt := []byte(rand.Text() + rand.Text())[:32]
		extra := join(binary.LittleEndian.AppendUint64(join(id[:]), number), []byte{version}, salt)
		sealed = append(sealed, append(join(salt), seal(key, salt, []byte("ZaloSyncMsgSecure"), message, extra)...))
	}
	return metadata, sealed, nil
}

func seal(secret, salt, info, plain, extra []byte) []byte {
	key, err := hkdf.Key(sha256.New, secret, salt, string(info), 32)
	if err != nil {
		panic(err) // only for wrong sizes
	}
	return sealWith(key, plain, extra)
}

func sealWith(key, plain, extra []byte) []byte {
	cipher, err := chacha20poly1305.New(key)
	if err != nil {
		panic(err)
	}
	nonce := []byte(rand.Text())[:nonceSize]
	return cipher.Seal(nonce, nonce, plain, extra)
}
