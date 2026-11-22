package routers

import (
	"net/http"
	"souleu/client/assets"

	"github.com/gorilla/mux"
)

func RegisterAssetsRoutes(r *mux.Router) {
	r.PathPrefix("/assets/").Handler(http.StripPrefix("/assets/", http.FileServer(http.FS(assets.Files)))).Methods("GET", "HEAD")
}
