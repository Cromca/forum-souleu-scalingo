package app

import (
	"crypto/sha512"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	backend "souleu/server/app"
	"souleu/server/config"
	"souleu/server/migrations"
)

func TestBrowserJourneyWithMySQL(t *testing.T) {
	raw := os.Getenv("TEST_MYSQL_URL")
	if raw == "" {
		t.Skip("TEST_MYSQL_URL is not set")
	}
	cfg, err := config.DatabaseConfigFromURL(raw)
	if err != nil {
		t.Fatal("invalid test database configuration")
	}
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal("could not open test database")
	}
	t.Cleanup(func() { db.Close() })
	if err := migrations.Seed(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JWT_SECRET", "dedicated-browser-test-secret-at-least-32")
	t.Setenv("COOKIE_SECURE", "true")
	router := NewRouter(backend.NewApp(db).Router)
	visit := func(method, path string, form url.Values, session *http.Cookie, status int) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if session != nil {
			request.AddCookie(session)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, request)
		if w.Code != status {
			t.Fatalf("%s %s returned %d, want %d", method, path, w.Code, status)
		}
		return w
	}
	registerAndLogin := func(prefix string) *http.Cookie {
		t.Helper()
		name := fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
		password := "Forum-Integration-Test!123"
		form := url.Values{"pseudo": {name}, "email": {name + "@example.invalid"}, "password": {password}}
		if redirect := visit("POST", "/register", form, nil, 303); redirect.Header().Get("Location") != "/login" {
			t.Fatal("registration did not redirect to login")
		}
		t.Cleanup(func() { db.Exec("DELETE FROM users WHERE pseudo = ?", name) })
		if prefix == "journeyReader" {
			legacy := fmt.Sprintf("%x", sha512.Sum512([]byte(password)))
			if _, err := db.Exec("UPDATE users SET passwd = ? WHERE pseudo = ?", legacy, name); err != nil {
				t.Fatal("could not prepare the legacy account")
			}
		}
		login := visit("POST", "/login", url.Values{"username": {name}, "password": {password}}, nil, 303)
		var encoded string
		if err := db.QueryRow("SELECT passwd FROM users WHERE pseudo = ?", name).Scan(&encoded); err != nil || !strings.HasPrefix(encoded, "pbkdf2-sha256$") {
			t.Fatal("an authenticated account did not have a salted password")
		}
		cookies := login.Result().Cookies()
		if len(cookies) != 1 || cookies[0].Name != "access_token" || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteLaxMode || cookies[0].MaxAge != 900 {
			t.Fatal("missing or unsafe session cookie")
		}
		return cookies[0]
	}
	author := registerAndLogin("journeyAuthor")
	reader := registerAndLogin("journeyReader")
	visit("GET", "/fils/create", nil, nil, 303)
	visit("GET", "/fils/create", nil, &http.Cookie{Name: "access_token", Value: "invalid"}, 303)
	visit("GET", "/dashboard", nil, author, 403)
	title := "Discussion du parcours"
	create := visit("POST", "/fils", url.Values{"titre": {title}, "tag_id": {"1"}}, author, 303)
	path := create.Header().Get("Location")
	id, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(path, "/fil/"), "/messages"))
	if err != nil || id <= 0 {
		t.Fatal("thread creation did not redirect to its discussion")
	}
	t.Cleanup(func() { db.Exec("DELETE FROM fils WHERE id = ?", id) })
	empty := visit("GET", path, nil, author, 200).Body.String()
	if !strings.Contains(empty, title) || !strings.Contains(empty, "Se déconnecter") || !strings.Contains(empty, "premier message") {
		t.Fatal("a new discussion must display its title, empty state, and session navigation")
	}
	message := "Première réponse du parcours."
	visit("POST", path, url.Values{"contenu": {message}}, reader, 303)
	if body := visit("GET", path, nil, nil, 200).Body.String(); !strings.Contains(body, message) {
		t.Fatal("a guest could not read the new reply")
	}
	thread := fmt.Sprintf("/fil/%d", id)
	visit("GET", thread+"/edit", nil, reader, 403)
	visit("GET", thread+"/edit", nil, author, 200)
	visit("POST", thread+"/delete", nil, reader, 403)
	clear := visit("POST", "/logout", nil, author, 303).Result().Cookies()
	if len(clear) != 1 || clear[0].MaxAge >= 0 || clear[0].Value != "" {
		t.Fatal("logout did not expire the session cookie")
	}
	if after := visit("GET", "/fils/create", nil, nil, 303); after.Header().Get("Location") != "/login" {
		t.Fatal("a signed-out visitor reached the creation form")
	}
	if page := visit("GET", "/page-inconnue", nil, nil, 404); !strings.Contains(page.Body.String(), "Soulèu") {
		t.Fatal("missing branded 404 page")
	}
}
