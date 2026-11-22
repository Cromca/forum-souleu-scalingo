package main

import (
	"os"
	"testing"
)

// Les conteneurs postdeploy et one-off de Scalingo ne disposent pas d'un port web.
func TestDatabaseCommandsWithoutWebEnvironment(t *testing.T) {
	url := os.Getenv("TEST_MYSQL_URL")
	if url == "" {
		t.Skip("TEST_MYSQL_URL absent")
	}
	t.Setenv("SCALINGO_MYSQL_URL", url)
	t.Setenv("MYSQL_CA_CERT", "")
	t.Setenv("JWT_SECRET", "")
	for _, tc := range []struct{ command, port string }{
		{"migrate", ""},
		{"seed", "0"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			t.Setenv("PORT", tc.port)
			if err := runn([]string{tc.command}); err != nil {
				t.Fatalf("%s sans configuration HTTP : %v", tc.command, err)
			}
		})
	}
}
