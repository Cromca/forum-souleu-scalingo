package auth

import (
	"errors"
	"fmt"
	"souleu/server/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	IsBan  int    `json:"is_ban"`
	jwt.RegisteredClaims
}

const TokenLifetime = 15 * time.Minute

func GenerateToken(userID string, role string, isBan int) (string, error) {
	now := time.Now()
	secret, err := config.JWTSecret()
	if err != nil {
		return "", err
	}

	claims := Claims{
		UserID: userID,
		Role:   role,
		IsBan:  isBan,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			Issuer:    "forum-api",
			Audience:  []string{"forum-front"},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(TokenLifetime)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(secret)
}

// ValidateToken verifie un JWT et retourne ses informations si le token est valide.
func ValidateToken(tokenString string) (*Claims, error) {
	secret, err := config.JWTSecret()
	if err != nil {
		return nil, err
	}
	// Claims recevra les donnees decodees depuis le token.
	claims := &Claims{}

	// ParseWithClaims analyse le token, verifie sa signature et remplit claims.
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			// On refuse tout algorithme different de HS256 pour eviter les signatures inattendues.
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf(
					"unexpected signing method: %v",
					token.Header["alg"],
				)
			}
			// Cette cle doit etre la meme que celle utilisee pour signer le token.
			return secret, nil
		},
		// Ces options garantissent que le token vient de l'API attendue
		// et qu'il est destine au bon client.
		jwt.WithIssuer("forum-api"),
		jwt.WithAudience("forum-front"),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)

	// Une erreur ici signifie que le token est mal forme, expire ou invalide.
	if err != nil {
		return nil, err
	}

	// Par securite, on verifie aussi le statut final du token parse.
	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	// Le token est valide : on retourne les claims utilisables par l'application.
	return claims, nil
}

func IsAdmin(claims *Claims) bool {
	if claims == nil {
		return false
	}
	return claims.Role == "admin"
}
