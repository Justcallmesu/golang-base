package main

import (
	"log/slog"
	"os"

	"justcallmesu.com/golang-base/internal/common/logger"
	"justcallmesu.com/golang-base/internal/config"
	"justcallmesu.com/golang-base/internal/database"
)

func main() {

	configData, configError := config.LoadConfig()

	if configError != nil {
		slog.Error("Error loading configuration", "error", configError)
		os.Exit(1)
	}

	slog.SetDefault(logger.New(configData.AppEnv))

	dbConnection, databaseError := database.InitConnection(configData.DatabaseConfig)

	if databaseError != nil {
		slog.Error("Error initializing database connection", "error", databaseError)
		os.Exit(1)
	}

	migrationError := database.Migrations(dbConnection)

	if migrationError != nil {
		slog.Error("Database migration failed", "error", migrationError)
		os.Exit(1)
	}
}
