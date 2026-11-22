package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"souleu/server/auth"
	"souleu/server/dto"
	"souleu/server/helper"
	"souleu/server/services"
	"strings"
)

type AuthController struct {
	service *services.AuthService
}

func InitAuthController(authService *services.AuthService) *AuthController {
	return &AuthController{service: authService}
}

func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")

	if !strings.Contains(contentType, "application/json") {
		helper.WriteError(w, http.StatusBadRequest, "ereur format")
		return
	}

	var data dto.RegisterRequestDto
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, "ereur decode")
		return
	}
	response, err := c.service.Register(data)
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	helper.WriteJSON(w, http.StatusCreated, response)
}

func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")

	if !strings.Contains(contentType, "application/json") {
		helper.WriteError(w, http.StatusBadRequest, "ereur format")
		return
	}
	var data dto.LoginRequestDto
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		helper.WriteError(w, http.StatusBadRequest, "ereur decode")
		return
	}

	response, err := c.service.Login(data)
	if err != nil {
		helper.WriteError(w, http.StatusUnauthorized, err.Error())
		return
	}

	helper.WriteJSON(w, http.StatusOK, response)
}

func (c *AuthController) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value("user").(*auth.Claims)
	if !ok || claims == nil {
		helper.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	helper.WriteJSON(w, http.StatusOK, map[string]any{
		"code":    http.StatusOK,
		"message": fmt.Sprintf("Hello %s, you are %s", claims.UserID, claims.Role),
		"user_id": claims.UserID,
		"role":    claims.Role,
	})
}
