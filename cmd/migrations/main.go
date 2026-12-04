package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"justcallmesu.com/golang-base/internal/common/logger"
	"justcallmesu.com/golang-base/internal/config"
	"justcallmesu.com/golang-base/internal/database"
)

const usage = `usage: migrations <command> [args]
commands:
  up                    apply all pending migrations
  up-by-one             apply the next pending migration
  up-to <version>       apply migrations up to and including <version>
  down                  roll back the last migration
  down-to <version>     roll back migrations down to <version>
  redo                  roll back the last migration and apply it again
  status                show which migrations are applied
  version               show the current schema version`

func main() {

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}

	command := os.Args[1]
	commandArguments := os.Args[2:]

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

	defer func() {

		sqlDB, sqlDbError := dbConnection.DB()

		if sqlDbError != nil {
			slog.Error("Error getting database instance", "error", sqlDbError)
			os.Exit(1)
		}

		sqlDbError = sqlDB.Close()

		if sqlDbError != nil {
			slog.Error("Error closing database connection", "error", sqlDbError)
			os.Exit(1)
		}

		slog.Info("Database connection closed successfully")
	}()

	migrationError := database.Migrations(context.Background(), dbConnection, command, commandArguments...)

	if migrationError != nil {
		slog.Error("Database migration failed", "error", migrationError)
		os.Exit(1)
	}
}
