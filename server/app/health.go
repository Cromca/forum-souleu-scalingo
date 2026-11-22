package app

import (
	"context"
	"net/http"
	"souleu/server/helper"
	"time"
)

type databasePinger interface {
	PingContext(context.Context) error
}

func HealthHandler(db databasePinger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		w.Header().Set("Cache-Control", "no-store")
		if err := db.PingContext(ctx); err != nil {
			helper.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "error", "database": "unavailable"})
			return
		}
		helper.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "database": "ok"})
	})
}
