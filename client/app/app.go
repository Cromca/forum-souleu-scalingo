package app

import (
	"net/http"
	"souleu/client/api"
	"souleu/client/controllers"
	"souleu/client/middleware"
	"souleu/client/routers"
	"souleu/client/services"
	"souleu/client/templates"

	"github.com/gorilla/mux"
)

// NewRouter construit les seules routes accessibles sur le port public.
func NewRouter(internal http.Handler) *mux.Router {
	views := templates.NewTemplatesManager()
	authAPI := api.InitAuthApi(internal)
	fils := services.InitFilService(api.InitFilApi(internal))
	auth := services.InitAuthService(authAPI)
	router := mux.NewRouter()
	router.NotFoundHandler = http.HandlerFunc(templates.NotFound)
	router.Handle("/health", internal).Methods(http.MethodGet)
	routers.RegisterAssetsRoutes(router)
	routers.RegisterProductRoutes(router, controllers.InitFilController(fils, views), middleware.AuthMiddleware(authAPI))
	routers.RegisterAuthRoutes(router, controllers.InitAuthController(auth, views))
	return router
}
