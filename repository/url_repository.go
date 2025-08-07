package repository

import (
	"context"
	"time"
	"url-shortener-2/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// The name of the collection we will use in the database.
const urlCollection = "urls"

// SaveURL saves a new URLMapping document into the database.
// It takes the database client, database name, and the URL data as input.
func SaveURL(db *mongo.Client, dbName string, urlMap *models.URLMapping) error {
	// Get a handle for the 'urls' collection.
	collection := db.Database(dbName).Collection(urlCollection)

	// Create a context with a timeout for the database operation.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Insert the document into the collection.
	_, err := collection.InsertOne(ctx, urlMap)
	return err
}

// FindURLByShortCode retrieves a URLMapping from the database using its short code.
// It returns the found document or an error if it doesn't exist.
func FindURLByShortCode(db *mongo.Client, dbName, shortCode string) (*models.URLMapping, error) {
	var urlMap models.URLMapping
	collection := db.Database(dbName).Collection(urlCollection)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Find one document that matches the filter (shortCode).
	// The result is decoded into the urlMap variable.
	err := collection.FindOne(ctx, bson.M{"shortCode": shortCode}).Decode(&urlMap)
	if err != nil {
		// The caller will check if this error is mongo.ErrNoDocuments
		return nil, err
	}

	return &urlMap, nil
}
