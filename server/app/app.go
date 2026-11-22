package app

import (
	"database/sql"
	"net/http"
	"souleu/server/controllers"
	"souleu/server/repositories"
	"souleu/server/routers"
	"souleu/server/services"

	"github.com/gorilla/mux"
)

type App struct {
	Router *mux.Router
}

// NewApp construit les gestionnaires métier partagés par le serveur de pages.
func NewApp(db *sql.DB) *App {
	fils := services.InitFilService(repositories.InitFilRepository(db))
	auth := services.InitAuthService(repositories.InitAuthRepository(db))
	root := mux.NewRouter()
	root.Handle("/health", HealthHandler(db)).Methods(http.MethodGet)
	internal := root.PathPrefix("/api").Subrouter()
	routers.RegisterFilRoutes(internal, controllers.InitFilController(fils))
	routers.AuthRoutes(internal, controllers.InitAuthController(auth))
	return &App{Router: root}
}
