package auth

import (
	"crypto/sha512"
	"encoding/hex"
	"testing"
)

func TestSaltedAndLegacyPasswords(t *testing.T) {
	const password = "Example password for tests!"
	first, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := HashPassword(password)
	if err != nil || first == second {
		t.Fatal("expected a new random salt for each password")
	}
	if ok, upgrade := VerifyPassword(password, first); !ok || upgrade {
		t.Fatal("current password did not verify")
	}
	if ok, _ := VerifyPassword("wrong", first); ok {
		t.Fatal("wrong password accepted")
	}
	old := sha512.Sum512([]byte(password))
	if ok, upgrade := VerifyPassword(password, hex.EncodeToString(old[:])); !ok || !upgrade {
		t.Fatal("legacy password should verify and need migration")
	}
	if ok, _ := VerifyPassword(password, passwordPrefix+"broken"); ok {
		t.Fatal("malformed hash accepted")
	}
}
