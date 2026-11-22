package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"souleu/server/auth"
	"testing"
)

func TestMeReturnsStructuredRole(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	request = request.WithContext(context.WithValue(request.Context(), "user", &auth.Claims{UserID: "42", Role: "admin"}))
	response := httptest.NewRecorder()
	(&AuthController{}).Me(response, request)
	var body struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		UserID  string `json:"user_id"`
		Role    string `json:"role"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusOK || body.Code != 200 || body.Message == "" || body.UserID != "42" || body.Role != "admin" {
		t.Fatal("/api/me contract does not match the client")
	}
}

func TestMeRequiresClaims(t *testing.T) {
	response := httptest.NewRecorder()
	(&AuthController{}).Me(response, httptest.NewRequest(http.MethodGet, "/api/me", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatal("unauthenticated /me request accepted")
	}
}
