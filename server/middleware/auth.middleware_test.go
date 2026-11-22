package middleware

import (
	"net/http"
	"net/http/httptest"
	"souleu/server/auth"
	"testing"
)

func TestDashboardRejectsOrdinaryUser(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-only-middleware-secret-at-least-thirty-two-characters")
	for _, role := range []string{"user", "admin"} {
		token, err := auth.GenerateToken("42", role, 0)
		if err != nil {
			t.Fatal(err)
		}
		called := false
		handler := AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			w.WriteHeader(http.StatusNoContent)
		}))
		request := httptest.NewRequest(http.MethodPut, "/api/dashboard/fil/1", nil)
		request.Header.Set("Authorization", "Bearer "+token)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if role == "user" && (response.Code != http.StatusForbidden || called) {
			t.Fatal("ordinary user reached an admin route")
		}
		if role == "admin" && (response.Code != http.StatusNoContent || !called) {
			t.Fatal("administrator could not reach the route")
		}
	}
}
