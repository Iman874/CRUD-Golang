package routes

import (
    "backend/controllers"

    "github.com/gorilla/mux"
)

func SetupRoutes(r *mux.Router) {
    // User routes
    r.HandleFunc("/api/users", controllers.GetUsers).Methods("GET")
    r.HandleFunc("/api/users/{id}", controllers.GetUser).Methods("GET")
    r.HandleFunc("/api/users", controllers.CreateUser).Methods("POST")
    r.HandleFunc("/api/users/{id}", controllers.UpdateUser).Methods("PUT")
    r.HandleFunc("/api/users/{id}", controllers.DeleteUser).Methods("DELETE")
}