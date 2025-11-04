package main

import (
	"blogAPI/database"
	"blogAPI/handlers"
	"blogAPI/middleware"
	"fmt"


	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	database.InitDB()
	// routes
	r := mux.NewRouter()


	// Public routes
	r.HandleFunc("/register", handlers.RegisterUser)
	r.HandleFunc("/login", handlers.Login)

	// protected routes
	protectRoutes := r.PathPrefix("/").Subrouter()
	protectRoutes.Use(middleware.AuthMiddleware)

	protectRoutes.HandleFunc("/create", handlers.CreatePost)

	// start the server
	fmt.Println("Server is running")
	err := http.ListenAndServe(":8081", r)
	if err != nil {
		panic(err)
	}
}
