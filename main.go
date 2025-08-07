package main

import (
	"context"
	"log"
	"net/http"
	"url-shortener-2/config"
	"url-shortener-2/db"
	"url-shortener-2/routes"

	"github.com/gorilla/mux"
)

func main() {
	// --- Step 1: Load Configuration ---
	// Load environment variables from the .env file.
	config.LoadConfig()
	mongoURI := config.GetEnv("MONGO_URI", "mongodb://localhost:27017")
	dbName := config.GetEnv("DB_NAME", "url_shortener_db")
	serverPort := config.GetEnv("SERVER_PORT", "8080")

	// --- Step 2: Connect to the Database ---
	// The db package handles the connection logic.
	client, err := db.ConnectDB(mongoURI)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	// Ensure the database connection is closed when the application exits.
	defer client.Disconnect(context.Background())

	// --- Step 3: Initialize the Router ---
	// We use gorilla/mux for powerful routing.
	router := mux.NewRouter()

	// --- Step 4: Set Up Routes ---
	// The routes package defines all our API endpoints.
	// We pass the router and the database client to it.
	routes.SetupRoutes(router, client, dbName)

	// --- Step 5: Start the HTTP Server ---
	log.Printf("Server starting on port %s...", serverPort)
	err = http.ListenAndServe(":"+serverPort, router)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
