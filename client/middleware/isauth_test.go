package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"souleu/client/api"
	"testing"
)

func TestDashboardAuthorization(t *testing.T) {
	for _, tc := range []struct {
		path, role string
		valid      bool
		want       int
	}{
		{"/dashboard", "user", true, http.StatusForbidden},
		{"/dashboard", "admin", true, http.StatusNoContent},
		{"/fils/create", "user", true, http.StatusNoContent},
		{"/fils/create", "", false, http.StatusSeeOther},
	} {
		t.Run(tc.path+tc.role, func(t *testing.T) {
			auth := api.InitAuthApi(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/me" || r.Header.Get("Authorization") != "Bearer test-token" {
					t.Fatal("requête d'authentification inattendue")
				}
				if !tc.valid {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				fmt.Fprintf(w, `{"message":"admin apparaît dans ce texte","role":%q}`, tc.role)
			}))
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.AddCookie(&http.Cookie{Name: "access_token", Value: "test-token"})
			w := httptest.NewRecorder()
			AuthMiddleware(auth)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})).ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Errorf("code=%d, attendu=%d", w.Code, tc.want)
			}
		})
	}
}

func TestDashboardWithoutSessionRedirectsToLogin(t *testing.T) {
	w := httptest.NewRecorder()
	AuthMiddleware(nil)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("la page privée ne doit pas être appelée")
	})).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
		t.Fatalf("redirection attendue vers /login, reçu %d", w.Code)
	}
}
