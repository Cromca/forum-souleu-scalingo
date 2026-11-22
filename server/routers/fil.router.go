package routers

import (
	"net/http"
	"souleu/server/controllers"
	"souleu/server/middleware"

	"github.com/gorilla/mux"
)

func RegisterFilRoutes(r *mux.Router, filController *controllers.FilControllers) {
	r.HandleFunc("/fils", filController.ReadAll).Methods("GET")
	r.HandleFunc("/fil/{id}", filController.ReadById).Methods("GET")
	r.Handle("/fils", middleware.AuthMiddleware(http.HandlerFunc(filController.CreateFil))).Methods("POST")

	r.HandleFunc("/fils/petanque", filController.FilsPetanque).Methods("GET")
	r.HandleFunc("/fils/cuisine", filController.FilsCuisine).Methods("GET")
	r.HandleFunc("/fils/nature", filController.FilsNature).Methods("GET")

	r.HandleFunc("/fil/{id}/messages", filController.GetMessagesByFil).Methods("GET")
	r.Handle("/fil/{id}/messages", middleware.AuthMiddleware(http.HandlerFunc(filController.CreateMessage))).Methods("POST")

	r.Handle("/message/reaction", middleware.AuthMiddleware(http.HandlerFunc(filController.AjoutReaction))).Methods("POST")
	r.Handle("/message/update", middleware.AuthMiddleware(http.HandlerFunc(filController.UpdateMessageById))).Methods("PUT")
	r.Handle("/message/delete", middleware.AuthMiddleware(http.HandlerFunc(filController.DeleteMessage))).Methods("DELETE")

	r.Handle("/fil/{id}", middleware.AuthMiddleware(http.HandlerFunc(filController.UpdateStatutFilById))).Methods("PUT")
	r.Handle("/dashboard/fil/{id}", middleware.AuthMiddleware(http.HandlerFunc(filController.UpdateFilById))).Methods("PUT")
	r.Handle("/fil/{id}", middleware.AuthMiddleware(http.HandlerFunc(filController.DeleteFilById))).Methods("DELETE")
}
