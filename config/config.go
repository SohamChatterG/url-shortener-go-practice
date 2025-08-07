package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// GetEnv reads an environment variable or returns a fallback value.
// It's a helper function to make loading config cleaner.
func GetEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// LoadConfig loads environment variables from a .env file.
// It's good practice to call this once at the start of your application.
func LoadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using default environment variables")
	}
}
