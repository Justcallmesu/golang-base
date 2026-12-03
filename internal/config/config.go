package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"justcallmesu.com/golang-base/internal/common/utils"
)

type Config struct {
	AppName            string
	AppEnv             string
	AppPort            string
	CORSAllowedOrigins []string

	// Database
	*DatabaseConfig

	// Cookies
	*CookieConfig

	// Seeder
	*SeederConfig

	// JWT
	*JWTConfig
}

type DatabaseConfig struct {
	DatabaseType     string
	DatabaseHost     string
	DatabasePort     string
	DatabaseUser     string
	DatabasePassword string
	DatabaseName     string
	SyncOnStart      bool
}

type CookieConfig struct {
	RefreshTokenName string
	AccessTokenName  string

	RefreshTokenExpiry time.Duration
	AccessTokenExpiry  time.Duration

	SecureCookies bool
}

type JWTConfig struct {
	JWTAccessTokenSecret  string
	JWTRefreshTokenSecret string

	JWTAccessTokenExpiry  time.Duration
	JWTRefreshTokenExpiry time.Duration

	Issuer string
}

type SeederConfig struct {
	AdminPassword string
}

func LoadConfig() (*Config, error) {

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	appEnv := utils.GetEnv("APP_ENV", "production")
	appName := utils.GetEnv("APP_NAME", "MyApp")

	refreshTokenExpiration, err := strconv.ParseInt(os.Getenv("COOKIE_REFRESH_EXPIRATION"), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid COOKIE_REFRESH_EXPIRATION value: %w", err)
	}

	accessTokenExpiration, err := strconv.ParseInt(os.Getenv("COOKIE_ACCESS_EXPIRATION"), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid COOKIE_ACCESS_EXPIRATION value: %w", err)
	}

	refreshTokenName := os.Getenv("COOKIE_REFRESH_TOKEN")
	if refreshTokenName == "" {
		return nil, fmt.Errorf("environment variable COOKIE_REFRESH_TOKEN is not set")
	}

	accessTokenName := os.Getenv("COOKIE_ACCESS_TOKEN")
	if accessTokenName == "" {
		return nil, fmt.Errorf("environment variable COOKIE_ACCESS_TOKEN is not set")
	}

	jwtAccessTokenExpiration, err := strconv.ParseInt(utils.GetEnv("JWT_ACCESS_EXPIRATION", "15"), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("error parsing JWT_ACCESS_EXPIRATION: %w", err)
	}

	jwtRefreshTokenExpiration, err := strconv.ParseInt(utils.GetEnv("JWT_REFRESH_EXPIRATION", "24"), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("error parsing JWT_REFRESH_EXPIRATION: %w", err)
	}

	accessTokenSecret := os.Getenv("JWT_ACCESS_SECRET")
	if accessTokenSecret == "" {
		return nil, errors.New("JWT_ACCESS_SECRET is not set")
	}

	refreshTokenSecret := os.Getenv("JWT_REFRESH_SECRET")
	if refreshTokenSecret == "" {
		return nil, errors.New("JWT_REFRESH_SECRET is not set")
	}

	allowedOrigins, corsErr := CORSAllowedOrigins(appEnv)
	if corsErr != nil {
		return nil, fmt.Errorf("error configuring CORS allowed origins: %w", corsErr)
	}

	databaseType := utils.GetDefaultValue(os.Getenv("DB_TYPE"), "postgres")
	databaseConfig, dbConfigErr := LoadDatabaseConfig(databaseType)
	if dbConfigErr != nil {
		return nil, fmt.Errorf("error configuring database: %w", dbConfigErr)
	}

	return &Config{
		AppName: utils.GetDefaultValue(os.Getenv("APP_NAME"), "MyApp"),
		AppEnv:  appEnv,
		AppPort: utils.GetDefaultValue(os.Getenv("APP_PORT"), "3000"),

		// Cookies
		CookieConfig: &CookieConfig{
			RefreshTokenName:   refreshTokenName,
			AccessTokenName:    accessTokenName,
			RefreshTokenExpiry: time.Duration(refreshTokenExpiration) * time.Hour,
			AccessTokenExpiry:  time.Duration(accessTokenExpiration) * time.Minute,
			SecureCookies:      appEnv != "development",
		},

		// Database
		DatabaseConfig: databaseConfig,

		// Seeder
		SeederConfig: &SeederConfig{
			AdminPassword: os.Getenv("SEED_ADMIN_PASSWORD"),
		},

		// JWT
		JWTConfig: &JWTConfig{
			JWTAccessTokenSecret:  accessTokenSecret,
			JWTRefreshTokenSecret: refreshTokenSecret,
			JWTAccessTokenExpiry:  time.Duration(jwtAccessTokenExpiration) * time.Minute,
			JWTRefreshTokenExpiry: time.Duration(jwtRefreshTokenExpiration) * time.Hour,
			Issuer:                appName,
		},

		CORSAllowedOrigins: allowedOrigins,
	}, nil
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

func LoadDatabaseConfig(databaseType string) (*DatabaseConfig, error) {
	syncOnStart, err := strconv.ParseBool(utils.GetEnv("DB_SYNC_ON_START", "false"))
	if err != nil {
		return nil, fmt.Errorf("error parsing DB_SYNC_ON_START: %w", err)
	}

	databaseType = strings.ToLower(databaseType)
	switch databaseType {
	case "mysql":
		return &DatabaseConfig{
			DatabaseType:     "mysql",
			DatabaseHost:     utils.GetDefaultValue(os.Getenv("DB_HOST"), "localhost"),
			DatabasePort:     utils.GetDefaultValue(os.Getenv("DB_PORT"), "3306"),
			DatabaseUser:     utils.GetDefaultValue(os.Getenv("DB_USER"), "root"),
			DatabasePassword: utils.GetDefaultValue(os.Getenv("DB_PASSWORD"), ""),
			DatabaseName:     utils.GetDefaultValue(os.Getenv("DB_NAME"), "golang_base"),
			SyncOnStart:      syncOnStart,
		}, nil
	case "postgres":
		return &DatabaseConfig{
			DatabaseType:     "postgres",
			DatabaseHost:     utils.GetDefaultValue(os.Getenv("DB_HOST"), "localhost"),
			DatabasePort:     utils.GetDefaultValue(os.Getenv("DB_PORT"), "5432"),
			DatabaseUser:     utils.GetDefaultValue(os.Getenv("DB_USER"), "postgres"),
			DatabasePassword: utils.GetDefaultValue(os.Getenv("DB_PASSWORD"), ""),
			DatabaseName:     utils.GetDefaultValue(os.Getenv("DB_NAME"), "golang_base"),
			SyncOnStart:      syncOnStart,
		}, nil
	default:
		return nil, fmt.Errorf("unsupported database type: %s", databaseType)

	}
}
