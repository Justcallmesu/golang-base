package database

import (
	"context"
	"embed"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"path"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/pressly/goose/v3"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"justcallmesu.com/golang-base/internal/config"
)

const (
	maxOpenConns    = 25
	maxIdleConns    = 25
	connMaxLifetime = 30 * time.Minute
	connMaxIdleTime = 5 * time.Minute
)

var gormConfig = &gorm.Config{
	TranslateError: true,
}

// allowedMigrationCommands lists the goose commands this app exposes.
// "create" and "fix" are left out because they write files, and the
// migrations are embedded in the binary. "reset" is left out because it
// runs every Down and wipes the whole schema.
var allowedMigrationCommands = map[string]bool{
	"up":        true,
	"up-by-one": true,
	"up-to":     true,
	"down":      true,
	"down-to":   true,
	"redo":      true,
	"status":    true,
	"version":   true,
}

//go:embed migrations/postgres/*.sql migrations/mysql/*.sql
var embedMigrations embed.FS

func InitConnection(databaseConfig *config.DatabaseConfig) (*gorm.DB, error) {
	databaseType := DatabaseType(databaseConfig.DatabaseType)

	var database *gorm.DB
	var err error

	switch databaseType {
	case MySQL:
		database, err = ConnectSQL(databaseConfig)
	case Postgres:
		database, err = ConnectPostgres(databaseConfig)
	default:
		return nil, fmt.Errorf("unsupported database type, supported types are: mysql, postgres")
	}

	if err != nil {
		return nil, err
	}

	databaseSQL, err := database.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	databaseSQL.SetMaxOpenConns(maxOpenConns)
	databaseSQL.SetMaxIdleConns(maxIdleConns)
	databaseSQL.SetConnMaxLifetime(connMaxLifetime)
	databaseSQL.SetConnMaxIdleTime(connMaxIdleTime)

	slog.Info("Database Connected Successfully")
	return database, nil
}

func CloseConnection(database *gorm.DB) error {
	sqlDB, err := database.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	err = sqlDB.Close()
	if err != nil {
		return fmt.Errorf("failed to close database connection: %w", err)
	}

	slog.Info("Database connection closed successfully")
	return nil
}

func ConnectSQL(databaseConfig *config.DatabaseConfig) (*gorm.DB, error) {
	mysqlConfig := mysqldriver.NewConfig()
	mysqlConfig.User = databaseConfig.DatabaseUser
	mysqlConfig.Passwd = databaseConfig.DatabasePassword
	mysqlConfig.Net = "tcp"
	mysqlConfig.Addr = net.JoinHostPort(databaseConfig.DatabaseHost, databaseConfig.DatabasePort)
	mysqlConfig.DBName = databaseConfig.DatabaseName
	mysqlConfig.ParseTime = true

	database, err := gorm.Open(mysql.Open(mysqlConfig.FormatDSN()), gormConfig)

	if err != nil {
		return nil, fmt.Errorf("SQL database connection failed: %w", err)
	}

	return database, nil
}

func ConnectPostgres(databaseConfig *config.DatabaseConfig) (*gorm.DB, error) {
	postgresURL := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(databaseConfig.DatabaseUser, databaseConfig.DatabasePassword),
		Host:     net.JoinHostPort(databaseConfig.DatabaseHost, databaseConfig.DatabasePort),
		Path:     "/" + databaseConfig.DatabaseName,
		RawQuery: "sslmode=disable",
	}

	database, err := gorm.Open(postgres.Open(postgresURL.String()), gormConfig)

	if err != nil {
		return nil, fmt.Errorf("postgres database connection failed: %w", err)
	}

	return database, nil
}

func Migrations(ctx context.Context, database *gorm.DB, command string, args ...string) error {

	if !allowedMigrationCommands[command] {
		return fmt.Errorf("unsupported migration command: %q, allowed: up, up-by-one, up-to, down, down-to, redo, status and version", command)
	}

	slog.Warn("Running migrations...", "command", command, "args", args)

	migrationsDirectory := path.Join("migrations", database.Name())
	databaseSQL, err := database.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect(database.Name()); err != nil {
		return fmt.Errorf("failed to set goose dialect: %w", err)
	}

	if err := goose.RunContext(ctx, command, databaseSQL, migrationsDirectory, args...); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	slog.Info("Migrations completed.", "command", command, "args", args)

	return nil

}
