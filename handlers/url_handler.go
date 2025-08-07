package handlers

import (
	"encoding/json"
	"net/http"
	"url-shortener-2/services"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/mongo"
)

// CreateShortURLHandler handles the HTTP request to shorten a URL.
// It depends on the database connection to pass to the service layer.
func CreateShortURLHandler(db *mongo.Client, dbName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Decode the incoming JSON request body.
		var requestBody struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}
		if requestBody.URL == "" {
			respondWithError(w, http.StatusBadRequest, "URL is required")
			return
		}

		// 2. Call the service layer to perform the business logic.
		urlMap, err := services.CreateShortURL(db, dbName, requestBody.URL)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to create short URL")
			return
		}

		// 3. Respond to the client with the result.
		respondWithJSON(w, http.StatusCreated, urlMap)
	}
}

// RedirectURLHandler handles redirecting the user to the original URL.
func RedirectURLHandler(db *mongo.Client, dbName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Get the short code from the URL path parameters.
		vars := mux.Vars(r)
		shortCode := vars["shortCode"]

		// 2. Call the service layer to find the original URL.
		urlMap, err := services.FindOriginalURL(db, dbName, shortCode)
		if err != nil {
			// Check if the error is because the document was not found.
			if err == mongo.ErrNoDocuments {
				respondWithError(w, http.StatusNotFound, "URL not found")
			} else {
				// Handle other potential database errors.
				respondWithError(w, http.StatusInternalServerError, "Database error")
			}
			return
		}

		// 3. Perform the HTTP redirect.
		http.Redirect(w, r, urlMap.OriginalURL, http.StatusFound)
	}
}
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

// respondWithJSON is a helper to send a JSON response.
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
