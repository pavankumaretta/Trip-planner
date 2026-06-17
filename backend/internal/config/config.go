package config

import "os"

type Config struct {
	Port               string
	AllowedOrigin      string
	GooglePlacesAPIKey string
	StorageMode        string
	DataFile           string
	AWSRegion          string
	DynamoDBTable      string
	DynamoDBEndpoint   string
}

func Load() Config {
	return Config{
		Port:               value("PORT", "8080"),
		AllowedOrigin:      value("ALLOWED_ORIGIN", "http://localhost:5173"),
		GooglePlacesAPIKey: os.Getenv("GOOGLE_PLACES_API_KEY"),
		StorageMode:        value("STORAGE_MODE", "local"),
		DataFile:           value("DATA_FILE", "./data/itineraries.json"),
		AWSRegion:          value("AWS_REGION", "us-east-1"),
		DynamoDBTable:      value("DYNAMODB_TABLE", "trip-planner-itineraries"),
		DynamoDBEndpoint:   os.Getenv("DYNAMODB_ENDPOINT"),
	}
}

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
