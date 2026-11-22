package routers

import (
	"net/http"
	"souleu/client/controllers"

	"github.com/gorilla/mux"
)

func RegisterProductRoutes(r *mux.Router, filController *controllers.FilControllers, protect func(http.Handler) http.Handler) {
	r.HandleFunc("/", filController.DisplayList).Methods("GET")
	r.HandleFunc("/all", filController.DisplayPaginationAll).Methods("GET")
	r.Handle("/search", protect(http.HandlerFunc(filController.DisplaySearch))).Methods("GET")

	r.HandleFunc("/fils/petanque", filController.DisplayPaginationPetanque).Methods("GET")
	r.HandleFunc("/fils/cuisine", filController.DisplayPaginationCuisine).Methods("GET")
	r.HandleFunc("/fils/nature", filController.DisplayPaginationNature).Methods("GET")

	r.HandleFunc("/fil/{id}/messages", filController.DisplayPaginationMessage).Methods("GET")
	r.Handle("/fil/{id}/messages", protect(http.HandlerFunc(filController.CreateMessage))).Methods("POST")

	r.Handle("/message/reaction", protect(http.HandlerFunc(filController.AjoutReaction))).Methods("POST")

	r.Handle("/fils/create", protect(http.HandlerFunc(filController.CreateForm))).Methods("GET")
	r.Handle("/fils", protect(http.HandlerFunc(filController.Create))).Methods("POST")

	r.Handle("/fil/{id}/edit", protect(http.HandlerFunc(filController.UpdateForm))).Methods("GET")
	r.Handle("/fil/{id}/update", protect(http.HandlerFunc(filController.UpdateFilById))).Methods("POST")
	r.Handle("/fil/{id}/delete", protect(http.HandlerFunc(filController.DeleteFilById))).Methods("POST")

	r.Handle("/message/edit", protect(http.HandlerFunc(filController.UpdateFormMessage))).Methods("GET")
	r.Handle("/message/update", protect(http.HandlerFunc(filController.UpdateMessageById))).Methods("POST")
	r.Handle("/message/delete", protect(http.HandlerFunc(filController.DeleteMessage))).Methods("POST")

	r.Handle("/dashboard", protect(http.HandlerFunc(filController.DashboardHandler))).Methods("GET")
}
