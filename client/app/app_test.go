package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPagesAssetsAndSecureLogin(t *testing.T) {
	t.Setenv("COOKIE_SECURE", "true")
	router := NewRouter(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/login":
			w.Write([]byte(`{"type":"Bearer","access_token":"test-token","expires_in":900}`))
		case "/api/fils":
			w.Write([]byte(`[]`))
		case "/health":
			w.Write([]byte(`{"status":"ok","database":"ok"}`))
		default:
			t.Errorf("requête publique transmise au routeur interne : %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	for _, route := range []string{"/health", "/", "/all", "/login", "/register", "/assets/css/menu.css", "/assets/img/logo.jpg"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, route, nil))
		if w.Code != http.StatusOK || w.Body.Len() == 0 {
			t.Errorf("%s : code=%d, taille=%d", route, w.Code, w.Body.Len())
		}
	}
	for _, route := range []string{"/api/fils", "/api/me", "/api/health", "/me"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, route, nil))
		if w.Code != http.StatusNotFound || !strings.Contains(w.Header().Get("Content-Type"), "text/html") {
			t.Errorf("%s : page HTML 404 attendue, obtenu %d", route, w.Code)
		}
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("username=demo&password=DemoPassword%21"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("connexion : code=%d", w.Code)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].MaxAge != 900 {
		t.Fatal("cookie de session HTTPS ou durée incorrects")
	}
}
