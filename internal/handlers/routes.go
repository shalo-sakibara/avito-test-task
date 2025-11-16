package handlers

import (
	"github.com/gorilla/mux"
)

func SetupRoutes(h *Handlers) *mux.Router {
	router := mux.NewRouter()

	// Эндпоинты команд
	router.HandleFunc("/team/add", h.CreateTeam).Methods("POST")
	router.HandleFunc("/team/get", h.GetTeam).Methods("GET")

	// Эндпоинты пользователей
	router.HandleFunc("/users/setIsActive", h.SetUserActive).Methods("POST")
	router.HandleFunc("/users/getReview", h.GetReview).Methods("GET")

	// Эндпоинты Pull Request'ов
	router.HandleFunc("/pullRequest/create", h.CreatePR).Methods("POST")
	router.HandleFunc("/pullRequest/merge", h.MergePR).Methods("POST")
	router.HandleFunc("/pullRequest/reassign", h.ReassignReviewer).Methods("POST")

	return router
}
