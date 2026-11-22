package app

import (
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"souleu/client/dto"
	"strings"
	"testing"
)

func TestFilteredPaginationPreservesNavigation(t *testing.T) {
	const query = "Pétanque & café + thé"
	fils := make([]dto.FilDto, 21)
	for i := range fils {
		fils[i] = dto.FilDto{Id: i + 1, Titre: query}
	}
	router := NewRouter(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/me":
			w.Write([]byte(`{"role":"user"}`))
		case "/api/fils", "/api/fils/petanque", "/api/fils/cuisine", "/api/fils/nature":
			json.NewEncoder(w).Encode(fils)
		default:
			http.NotFound(w, r)
		}
	}))
	links := regexp.MustCompile(`href="([^"]*\?[^"]*page=[^"]*)"`)
	for _, path := range []string{"/search", "/fils/petanque", "/fils/cuisine", "/fils/nature"} {
		t.Run(path, func(t *testing.T) {
			args := url.Values{"page": {"1"}, "nbr_vis": {"10"}}
			if path == "/search" {
				args.Set("query", query)
			}
			request := httptest.NewRequest(http.MethodGet, path+"?"+args.Encode(), nil)
			request.AddCookie(&http.Cookie{Name: "access_token", Value: "test-session"})
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			body := response.Body.String()
			if response.Code != 200 || !strings.Contains(body, `<form method="GET" action="`+path+`">`) {
				t.Fatalf("sélecteur de taille de page indisponible sur %s", path)
			}
			if path == "/search" && !strings.Contains(html.UnescapeString(body), `name="query" value="`+query+`"`) {
				t.Error("la sélection de la taille de page perd la recherche")
			}
			pageLinks := links.FindAllStringSubmatch(body, -1)
			if len(pageLinks) != 2 {
				t.Fatalf("deux liens de pagination attendus, obtenu %d", len(pageLinks))
			}
			for i, page := range []string{"0", "2"} {
				u, err := url.Parse(html.UnescapeString(pageLinks[i][1]))
				if err != nil || u.Path != path || u.Query().Get("page") != page ||
					u.Query().Get("nbr_vis") != "10" || u.Query().Get("query") != args.Get("query") {
					t.Errorf("lien de pagination inattendu : %s", pageLinks[i][1])
				}
			}
		})
	}
}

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
