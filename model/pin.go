package model

import (
	"crypto/md5"
	"encoding/hex"
)

// EncryptPin returns the form in which Zalo stores the PIN of the hidden chats.
func EncryptPin(pin string) string {
	sum := md5.Sum([]byte(pin))
	return hex.EncodeToString(sum[:])
}

// ValidatePin says whether pin belongs to an encrypted PIN, as GetHiddenConversations returns it.
func ValidatePin(encryptedPin, pin string) bool { return EncryptPin(pin) == encryptedPin }
