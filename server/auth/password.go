package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

// The algorithm and work factor are stored with each hash so old records remain readable.
const passwordPrefix = "pbkdf2-sha256$600000$"
const passwordIterations = 600_000

func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	rand.Read(salt)
	key, err := pbkdf2.Key(sha256.New, password, salt, passwordIterations, sha256.Size)
	if err != nil {
		return "", err
	}
	return passwordPrefix + hex.EncodeToString(salt) + "$" + hex.EncodeToString(key), nil
}

func VerifyPassword(password, stored string) (valid, needsUpgrade bool) {
	if body, ok := strings.CutPrefix(stored, passwordPrefix); ok {
		saltHex, digestHex, found := strings.Cut(body, "$")
		if !found || len(saltHex) != 32 || len(digestHex) != 2*sha256.Size {
			return false, false
		}
		salt, saltErr := hex.DecodeString(saltHex)
		want, digestErr := hex.DecodeString(digestHex)
		if saltErr != nil || digestErr != nil {
			return false, false
		}
		got, err := pbkdf2.Key(sha256.New, password, salt, passwordIterations, sha256.Size)
		return err == nil && subtle.ConstantTimeCompare(got, want) == 1, false
	}
	// The original forum stored unsalted SHA-512 in hex.
	if len(stored) != 2*sha512.Size {
		return false, false
	}
	want, err := hex.DecodeString(stored)
	got := sha512.Sum512([]byte(password))
	valid = err == nil && subtle.ConstantTimeCompare(got[:], want) == 1
	return valid, valid
}
