package services

import (
	"errors"
	"net/http"
	"souleu/server/auth"
	"souleu/server/dto"
	"souleu/server/repositories"
	"strconv"
	"strings"
	"unicode"
)

type AuthService struct {
	authRepository *repositories.AuthRepository
}

func InitAuthService(authRepository *repositories.AuthRepository) *AuthService {
	return &AuthService{authRepository: authRepository}
}

func (s *AuthService) Register(data dto.RegisterRequestDto) (*dto.RegisterResponseDto, error) {
	data.Pseudo = strings.TrimSpace(data.Pseudo)
	data.Email = strings.TrimSpace(data.Email)

	if data.Pseudo == "" || data.Email == "" || data.Password == "" {
		return nil, errors.New("tous les champs sont obligatoires")
	}

	if !isPasswordValid(data.Password) {
		return nil, errors.New("le mot de passe doit contenir au minimum 12 caracteres, une majuscule et un caractere special")
	}

	exists, err := s.authRepository.UserExists(data.Pseudo, data.Email)
	if err != nil {
		return nil, errors.New("inscription temporairement indisponible")
	}

	if exists {
		return nil, errors.New("pseudo ou email deja utilise")
	}

	hashedPassword, err := auth.HashPassword(data.Password)
	if err != nil {
		return nil, errors.New("inscription temporairement indisponible")
	}

	userId, err := s.authRepository.Register(data.Pseudo, data.Email, hashedPassword)
	if err != nil {
		return nil, errors.New("impossible d’enregistrer ce compte")
	}

	return &dto.RegisterResponseDto{
		Code:    http.StatusCreated,
		Message: "utilisateur inscrit avec succes",
		UserId:  userId,
	}, nil
}

func (s *AuthService) Login(data dto.LoginRequestDto) (*dto.LoginResponseDto, error) {
	data.Username = strings.TrimSpace(data.Username)

	if data.Username == "" || data.Password == "" {
		return nil, errors.New("identifiant et mot de passe obligatoires")
	}

	user, err := s.authRepository.FindByUsernameOrEmail(data.Username)
	if err != nil {
		return nil, errors.New("identifiants invalides")
	}

	if user.IsBan == 1 {
		return nil, errors.New("compte banni")
	}

	valid, needsUpgrade := auth.VerifyPassword(data.Password, user.Passwd)
	if !valid {
		return nil, errors.New("identifiants invalides")
	}
	if needsUpgrade {
		upgraded, err := auth.HashPassword(data.Password)
		if err != nil {
			return nil, errors.New("connexion temporairement indisponible")
		}
		if err := s.authRepository.UpgradePassword(user.Id, user.Passwd, upgraded); err != nil {
			return nil, errors.New("connexion temporairement indisponible")
		}
	}

	role := "user"
	if user.IsAdmin == 1 {
		role = "admin"
	}

	token, err := auth.GenerateToken(strconv.Itoa(user.Id), role, user.IsBan)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponseDto{
		Type:        "Bearer",
		AccessToken: token,
		ExpiresIn:   int(auth.TokenLifetime.Seconds()),
	}, nil
}

func isPasswordValid(password string) bool {
	if len(password) < 12 {
		return false
	}

	hasUpper := false
	hasSpecial := false

	for _, char := range password {
		if unicode.IsUpper(char) {
			hasUpper = true
		}

		if unicode.IsPunct(char) || unicode.IsSymbol(char) {
			hasSpecial = true
		}
	}

	return hasUpper && hasSpecial
}

func (s *AuthService) GetProfile(userID int64) (*dto.UserResponseDto, error) {
	user, err := s.authRepository.FindByID(userID)
	if err != nil {
		return nil, errors.New("utilisateur introuvable")
	}

	role := "user"
	if user.IsAdmin == 1 {
		role = "admin"
	}

	// On retourne le beau DTO tout propre
	return &dto.UserResponseDto{
		Id:      int64(user.Id),
		Pseudo:  user.Pseudo,
		Email:   user.Email,
		Role:    role,
		IsAdmin: user.IsAdmin != 0,
		IsBan:   user.IsBan != 0,
	}, nil
}
