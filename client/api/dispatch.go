package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"time"
)

// dispatch exécute directement un gestionnaire métier dans le processus du forum.
// Le recorder collecte son statut, ses en-têtes et son JSON sans ouvrir de socket.
func dispatch(handler http.Handler, req *http.Request) (*http.Response, error) {
	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()
	if req.Body != nil {
		defer req.Body.Close()
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req.WithContext(ctx))
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return w.Result(), nil
}
