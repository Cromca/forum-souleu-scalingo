package app

import (
	"database/sql"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	backend "souleu/server/app"
	"souleu/server/config"
)

func TestPublicHealthReflectsMySQLAvailability(t *testing.T) {
	raw := os.Getenv("TEST_MYSQL_URL")
	if raw == "" {
		t.Skip("TEST_MYSQL_URL absent")
	}
	cfg, err := config.DatabaseConfigFromURL(raw)
	if err != nil {
		t.Fatal("configuration MySQL de test invalide")
	}
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal("impossible d’ouvrir le pool MySQL de test")
	}
	t.Cleanup(func() { db.Close() })
	router := NewRouter(backend.NewApp(db).Router)
	check := func(code int, status, database string) {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
		if w.Code != code || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("/health : code %d, Cache-Control %q, Content-Type %q", w.Code, w.Header().Get("Cache-Control"), w.Header().Get("Content-Type"))
		}
		want := map[string]string{"status": status, "database": database}
		var got map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || !maps.Equal(got, want) {
			t.Fatal("le JSON de /health doit contenir uniquement les statuts du forum et de MySQL")
		}
	}
	check(http.StatusOK, "ok", "ok")
	// Seul le pool de ce test est fermé. Le serveur MySQL reste accessible aux autres tests.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	check(http.StatusServiceUnavailable, "error", "unavailable")
}
