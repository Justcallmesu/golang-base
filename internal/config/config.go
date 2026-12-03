package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func LoadConfig() error {

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("error loading .env file: %w", err)
	}
	return nil
}

func CORSAllowedOrigins(appEnv string) ([]string, error) {
	corsOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	origins := []string{}

	if corsOrigins == "" && appEnv != "development" {
		return nil, errors.New("CORS_ALLOWED_ORIGINS environment variable is required unless APP_ENV is set to 'development'")
	}

	if corsOrigins != "" {
		origins = strings.Split(corsOrigins, ",")
	} else if appEnv == "development" {
		origins = []string{"http://localhost:3000", "http://localhost:5173"}
	}

	cleanedOrigins := make([]string, 0, len(origins))

	for _, origin := range origins {
		var trimmedOrigin = strings.TrimSpace(origin)
		if trimmedOrigin == "" {
			return nil, errors.New("CORS_ALLOWED_ORIGINS contains an empty origin")
		}

		if strings.Contains(trimmedOrigin, "*") {
			return nil, errors.New("CORS_ALLOWED_ORIGINS cannot contain a wildcard '*' origin for security reasons")
		}

		if !strings.HasPrefix(trimmedOrigin, "http://") && !strings.HasPrefix(trimmedOrigin, "https://") {
			return nil, fmt.Errorf("CORS_ALLOWED_ORIGINS contains an invalid origin: %s. Origins must start with http:// or https://", trimmedOrigin)
		}

		if strings.HasSuffix(trimmedOrigin, "/") {
			return nil, fmt.Errorf("CORS_ALLOWED_ORIGINS contains an invalid origin: %s. Origins must not end with a trailing slash", trimmedOrigin)
		}

		cleanedOrigins = append(cleanedOrigins, trimmedOrigin)
	}

	return cleanedOrigins, nil
}
