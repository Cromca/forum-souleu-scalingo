package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "test-only-secret-with-more-than-thirty-two-characters"

func TestTokenRoundTripAndWrongSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)
	token, err := GenerateToken("42", "user", 0)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ValidateToken(token)
	if err != nil || claims.UserID != "42" || claims.Role != "user" {
		t.Fatal("valid token rejected or claims lost")
	}
	t.Setenv("JWT_SECRET", "a-different-test-only-secret-more-than-32-characters")
	if _, err := ValidateToken(token); err == nil {
		t.Fatal("token signed with a different key accepted")
	}
}

func TestTokenRequiresSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	if _, err := GenerateToken("42", "user", 0); err == nil {
		t.Fatal("token generated without JWT_SECRET")
	}
	if _, err := ValidateToken("anything"); err == nil {
		t.Fatal("token validated without JWT_SECRET")
	}
}

func TestTokenRejectsExpiredMissingExpiryAndWrongAudience(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)
	for _, scenario := range []string{"expired", "no_expiry", "wrong_audience"} {
		t.Run(scenario, func(t *testing.T) {
			claims := Claims{UserID: "42", Role: "user", RegisteredClaims: jwt.RegisteredClaims{
				Issuer: "forum-api", Audience: jwt.ClaimStrings{"forum-front"},
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			}}
			switch scenario {
			case "expired":
				claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour))
			case "no_expiry":
				claims.ExpiresAt = nil
			case "wrong_audience":
				claims.Audience = jwt.ClaimStrings{"other-app"}
			}
			token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := ValidateToken(token); err == nil {
				t.Fatal("invalid claims accepted")
			}
		})
	}
}
