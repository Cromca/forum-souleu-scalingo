package middleware

import (
	"context"
	"net/http"
	"souleu/client/api"
	"souleu/client/dto"
	"strings"
)

type sessionUserKey struct{}

// CurrentUser renvoie l'identité vérifiée pour la requête en cours.
func CurrentUser(ctx context.Context) dto.MeResponseDto {
	user, _ := ctx.Value(sessionUserKey{}).(dto.MeResponseDto)
	return user
}

// AuthMiddleware vérifie la session auprès du gestionnaire métier, y compris pour les lectures privées.
func AuthMiddleware(auth *api.AuthApi) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("access_token")
			if err != nil || strings.TrimSpace(cookie.Value) == "" {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			user, err := auth.Me(cookie.Value)
			if err != nil {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			if (r.URL.Path == "/dashboard" || strings.HasPrefix(r.URL.Path, "/dashboard/")) && user.Role != "admin" {
				http.Error(w, "Accès réservé aux administrateurs", http.StatusForbidden)
				return
			}
			ctx := context.WithValue(r.Context(), sessionUserKey{}, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
