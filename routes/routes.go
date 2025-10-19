package routes

import (
	"act.com.et/auth/go-auth-api/controllers"
	"act.com.et/auth/go-auth-api/middlewares"
	"github.com/gorilla/mux"
)

func SetupRouter() *mux.Router {
	router := mux.NewRouter()

	router.HandleFunc("/register", controllers.RegisterHandler).Methods("POST")
	router.HandleFunc("/login", controllers.LoginHandler).Methods("GET")
	api := router.PathPrefix("/api").Subrouter()
	api.Use(middlewares.JWTAuth) // 🔐 Protect all /api routes
	api.HandleFunc("/profile", controllers.ProfileHandler).Methods("GET")
	return router
}
