package utils

import (
	"errors"
	"log"
	"os"
)

func GetApiKey() (string, error) {
	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		log.Printf("Error: API_KEY environment variable not set")
		return "", errors.New("API_KEY environment variable not set")
	}
	return apiKey, nil
}
