package main

import (
	"backend/config"
	"backend/routes"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func main() {
	// Initialize Database
	config.ConnectDB()

	// Initialize Router
	r := mux.NewRouter()

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	// Setup Routes
	routes.SetupRoutes(r)

	// Create handler with CORS
	handler := c.Handler(r)

	// Start Server
	fmt.Println("Server is running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
