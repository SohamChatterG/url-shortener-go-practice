package services

import (
	"crypto/rand"
	"encoding/base64"
	"url-shortener-2/models"
	"url-shortener-2/repository"

	"go.mongodb.org/mongo-driver/mongo"
)

// CreateShortURL orchestrates the creation of a new short URL.
// It contains the business logic: generate a code, then save it.
func CreateShortURL(db *mongo.Client, dbName, originalURL string) (*models.URLMapping, error) {
	// 1. Business Logic: Generate a unique short code.
	// In a real-world app, you'd also check for collisions here.
	shortCode, err := generateShortCode(6)
	if err != nil {
		return nil, err
	}

	// 2. Create the data model.
	urlMap := &models.URLMapping{
		ShortCode:   shortCode,
		OriginalURL: originalURL,
	}

	// 3. Call the repository to persist the data.
	err = repository.SaveURL(db, dbName, urlMap)
	if err != nil {
		return nil, err
	}

	return urlMap, nil
}

// FindOriginalURL finds the original URL for a given short code.
// This function acts as a simple pass-through to the repository in this case.
func FindOriginalURL(db *mongo.Client, dbName, shortCode string) (*models.URLMapping, error) {
	// Call the repository to fetch the data.
	return repository.FindURLByShortCode(db, dbName, shortCode)
}

// generateShortCode is a private helper function for this service.
// It creates a random, URL-safe string.
func generateShortCode(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	// URLEncoding is safe for URLs and filenames.
	return base64.URLEncoding.EncodeToString(bytes)[:length], nil
}
