package api

import (
	"errors"
	"net/http"
)

type StatusError struct {
	Code int
}

func (e StatusError) Error() string {
	switch e.Code {
	case http.StatusBadRequest:
		return "Les données sont invalides ou la discussion est fermée."
	case http.StatusUnauthorized:
		return "Connectez-vous pour continuer."
	case http.StatusForbidden:
		return "Vous n’avez pas les droits pour effectuer cette action."
	case http.StatusNotFound:
		return "Élément introuvable."
	default:
		return "Le forum ne peut pas traiter cette demande."
	}
}

func WriteError(w http.ResponseWriter, err error) {
	var status StatusError
	if !errors.As(err, &status) {
		status.Code = http.StatusInternalServerError
	}
	http.Error(w, status.Error(), status.Code)
}
