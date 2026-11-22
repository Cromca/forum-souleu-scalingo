package config

import (
	"fmt"
	"os"
	"strconv"
)

func Port(fallback string) (string, error) {
	port, present := os.LookupEnv("PORT")
	if !present {
		port = fallback
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return "", fmt.Errorf("PORT doit être un nombre entre 1 et 65535")
	}
	return port, nil
}

func SecureCookies() bool {
	// Le proxy de Scalingo termine TLS avant de joindre le conteneur.
	return os.Getenv("COOKIE_SECURE") == "true" || os.Getenv("SCALINGO_APP_NAME") != ""
}
