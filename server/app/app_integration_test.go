package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"souleu/server/config"
	"souleu/server/migrations"
	"testing"
	"time"
)

// This test uses only its own users and thread in a dedicated test database.
func TestForumHTTPAuthorAndAdminPermissions(t *testing.T) {
	raw := os.Getenv("TEST_MYSQL_URL")
	if raw == "" {
		t.Skip("TEST_MYSQL_URL is not set")
	}
	cfg, err := config.DatabaseConfigFromURL(raw)
	if err != nil {
		t.Fatal("invalid TEST_MYSQL_URL")
	}
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal("cannot open the test database")
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := migrations.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JWT_SECRET", "integration-only-secret-at-least-thirty-two-characters")
	application := NewApp(db)
	request := func(method, path, token string, payload any, want int) []byte {
		t.Helper()
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(body)).WithContext(ctx)
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		response := httptest.NewRecorder()
		application.Router.ServeHTTP(response, r)
		if response.Code != want {
			t.Fatalf("%s %s: status %d, want %d", method, path, response.Code, want)
		}
		return response.Body.Bytes()
	}
	var userIDs []int64
	var threadID int
	defer func() {
		if threadID != 0 {
			db.Exec("DELETE FROM fils WHERE id = ?", threadID)
		}
		for _, id := range userIDs {
			db.Exec("DELETE FROM users WHERE id = ?", id)
		}
	}()
	tokens := make(map[string]string)
	for _, role := range []string{"author", "other", "admin"} {
		name := fmt.Sprintf("http_%s_%d", role, time.Now().UnixNano())
		password := "Integration-Password-Only!123"
		body := request(http.MethodPost, "/api/register", "", map[string]string{
			"pseudo": name, "email": name + "@example.invalid", "password": password,
		}, http.StatusCreated)
		var registered struct {
			UserID int64 `json:"user_id"`
		}
		if err := json.Unmarshal(body, &registered); err != nil || registered.UserID == 0 {
			t.Fatal("register did not return a user ID")
		}
		userIDs = append(userIDs, registered.UserID)
		if role == "admin" {
			if _, err := db.ExecContext(ctx, "UPDATE users SET is_admin = TRUE WHERE id = ?", registered.UserID); err != nil {
				t.Fatal(err)
			}
		}
		body = request(http.MethodPost, "/api/login", "", map[string]string{"username": name, "password": password}, http.StatusOK)
		var loggedIn struct {
			AccessToken string `json:"access_token"`
		}
		if err := json.Unmarshal(body, &loggedIn); err != nil || loggedIn.AccessToken == "" {
			t.Fatal("login did not return an access token")
		}
		tokens[role] = loggedIn.AccessToken
	}
	request(http.MethodGet, "/health", "", nil, http.StatusOK)
	request(http.MethodGet, "/api/me", tokens["author"], nil, http.StatusOK)
	thread := map[string]any{"titre": "Initial title", "tag_c": map[string]int{"id": 1}}
	request(http.MethodPost, "/api/fils", "", thread, http.StatusUnauthorized)
	body := request(http.MethodPost, "/api/fils", tokens["author"], thread, http.StatusCreated)
	var created struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(body, &created); err != nil || created.ID == 0 {
		t.Fatal("thread creation did not return an ID")
	}
	threadID = created.ID
	path := fmt.Sprintf("/api/fil/%d", threadID)
	thread["titre"] = "Changed by author"
	request(http.MethodPut, path, tokens["other"], thread, http.StatusForbidden)
	request(http.MethodPut, path, tokens["author"], thread, http.StatusOK)
	var title string
	if err := db.QueryRowContext(ctx, "SELECT titre FROM fils WHERE id = ?", threadID).Scan(&title); err != nil || title != "Changed by author" {
		t.Fatal("author edit did not persist")
	}
	message := map[string]string{"contenu": "Integration message"}
	request(http.MethodPost, path+"/messages", tokens["author"], message, http.StatusCreated)
	request(http.MethodPost, path+"/messages", tokens["author"], map[string]string{"contenu": "Second message"}, http.StatusCreated)
	if _, err := db.ExecContext(ctx, "UPDATE messages SET date_publication = '2026-01-01 12:00:00' WHERE fk_fil = ?", threadID); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ tri, premier string }{
		{"recent", "Second message"},
		{"chronologique", "Integration message"},
		{"popularite", "Integration message"},
	} {
		result := request(http.MethodGet, path+"/messages?tri="+tc.tri, "", nil, http.StatusOK)
		var messages []struct{ Contenu string }
		if err := json.Unmarshal(result, &messages); err != nil || len(messages) != 2 || messages[0].Contenu != tc.premier {
			t.Errorf("tri %s incohérent pour deux messages publiés à la même seconde", tc.tri)
		}
	}
	adminPath := fmt.Sprintf("/api/dashboard/fil/%d", threadID)
	request(http.MethodPut, adminPath, tokens["author"], map[string]string{"statut": "fermé"}, http.StatusForbidden)
	request(http.MethodPut, adminPath, tokens["admin"], map[string]string{"statut": "fermé"}, http.StatusOK)
	request(http.MethodPost, path+"/messages", tokens["author"], message, http.StatusBadRequest)
	request(http.MethodDelete, path, tokens["other"], nil, http.StatusForbidden)
	request(http.MethodDelete, path, tokens["admin"], nil, http.StatusOK)
}
