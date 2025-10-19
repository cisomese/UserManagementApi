package main

import (
	"log"
	"net/http"

	"act.com.et/auth/go-auth-api/database"
	"act.com.et/auth/go-auth-api/models"
	"act.com.et/auth/go-auth-api/routes"
)

func main() {
	database.Connect()
	database.DB.AutoMigrate(&models.User{})

	router := routes.SetupRouter()
	log.Println("Server running on :9000")
	log.Fatal(http.ListenAndServe(":9000", router))
}
