package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"souleu/client/dto"
)

// AuthApi contient le gestionnaire interne chargé de l'authentification.
type AuthApi struct {
	handler http.Handler
}

// InitAuthApi initialise le client d'authentification avec le gestionnaire interne.
func InitAuthApi(handler http.Handler) *AuthApi {
	return &AuthApi{handler: handler}
}

// Login envoie les identifiants a la route POST /login de l'API.
func (api *AuthApi) Login(data dto.LoginRequestDto) (dto.LoginResponseDto, error) {
	payload, err := json.Marshal(data)
	if err != nil {
		return dto.LoginResponseDto{}, err
	}

	req, err := http.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(payload))
	if err != nil {
		return dto.LoginResponseDto{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := dispatch(api.handler, req)
	if err != nil {
		return dto.LoginResponseDto{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return dto.LoginResponseDto{}, fmt.Errorf("identifiant ou mot de passe incorrect")
	}

	var result dto.LoginResponseDto
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return dto.LoginResponseDto{}, fmt.Errorf("Erreur decode token - %s", err.Error())
	}

	return result, nil
}

// Me appelle la route protegee GET /me avec le token JWT de l'utilisateur.
// La reponse JSON est decodee directement dans MeResponseDto pour eviter de manipuler une string brute.
func (api *AuthApi) Me(token string) (dto.MeResponseDto, error) {

	// Creation de la requete HTTP vers la couche métier.
	request, requestErr := http.NewRequest(http.MethodGet, "/api/me", nil)
	if requestErr != nil {
		return dto.MeResponseDto{}, fmt.Errorf("Erreur request (auth.me) : %v", requestErr)
	}

	cleanToken := strings.TrimSpace(strings.TrimPrefix(token, "Bearer"))

	// Le token est envoyé proprement au format Bearer.
	request.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cleanToken))

	response, responseErr := dispatch(api.handler, request)
	if responseErr != nil {
		return dto.MeResponseDto{}, fmt.Errorf("Erreur envois (auth.me) : %v", responseErr)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return dto.MeResponseDto{}, fmt.Errorf("Erreur result (auth.me) - Code : %v", response.StatusCode)
	}

	// Decode le body JSON dans le DTO :
	// {"code":200,"message":"Hello user 1 with role admin"}
	var data dto.MeResponseDto
	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		return dto.MeResponseDto{}, fmt.Errorf("Erreur decode me - %s", err.Error())
	}

	return data, nil
}

func (api *AuthApi) Register(data dto.RegisterRequestDto) (dto.RegisterResponseDto, error) {
	payload, err := json.Marshal(data)
	if err != nil {
		return dto.RegisterResponseDto{}, err
	}

	req, err := http.NewRequest(http.MethodPost, "/api/register", bytes.NewReader(payload))
	if err != nil {
		return dto.RegisterResponseDto{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := dispatch(api.handler, req)
	if err != nil {
		return dto.RegisterResponseDto{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errorResult struct {
			Message string `json:"error"`
		}
		if json.NewDecoder(resp.Body).Decode(&errorResult) == nil && errorResult.Message != "" {
			return dto.RegisterResponseDto{}, fmt.Errorf("%s", errorResult.Message)
		}
		return dto.RegisterResponseDto{}, fmt.Errorf("erreur d'inscription - code %v", resp.StatusCode)
	}

	var result dto.RegisterResponseDto
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return dto.RegisterResponseDto{}, fmt.Errorf("erreur décodage réponse inscription - %s", err.Error())
	}

	return result, nil
}
