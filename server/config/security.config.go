package config

import (
	"errors"
	"os"
	"strings"
)

func JWTSecret() ([]byte, error) {
	secret := os.Getenv("JWT_SECRET")
	if len(strings.TrimSpace(secret)) < 32 {
		return nil, errors.New("JWT_SECRET must contain at least 32 characters")
	}
	return []byte(secret), nil
}
