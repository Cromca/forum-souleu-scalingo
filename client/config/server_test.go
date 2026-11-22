package config

import "testing"

func TestPortValidation(t *testing.T) {
	for _, value := range []string{"8080", "0", "65536", "localhost:8080", ""} {
		t.Setenv("PORT", value)
		port, err := Port("3000")
		if value == "8080" {
			if err != nil || port != value {
				t.Fatal("PORT fourni par la plateforme doit être utilisé")
			}
		} else if err == nil {
			t.Errorf("PORT invalide accepté: %q", value)
		}
	}
}
