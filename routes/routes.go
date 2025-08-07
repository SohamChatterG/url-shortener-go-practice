package routes

import (
	"url-shortener-2/handlers"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/mongo"
)

// SetupRoutes configures the router with all the application's endpoints.
// It takes the router and the database connection as input.
func SetupRoutes(router *mux.Router, db *mongo.Client, dbName string) {
	// Define the POST endpoint for creating a short URL.
	// It's handled by the CreateShortURLHandler.
	router.HandleFunc("/shorten", handlers.CreateShortURLHandler(db, dbName)).Methods("POST")

	// Define the GET endpoint for redirecting.
	// The {shortCode} part is a path variable that can be extracted.
	router.HandleFunc("/{shortCode}", handlers.RedirectURLHandler(db, dbName)).Methods("GET")
}
