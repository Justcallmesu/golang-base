package database

import (
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"justcallmesu.com/golang-base/internal/app/models"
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

func Migrations(database *gorm.DB) error {

	slog.Warn("Running migrations...")

	migrateError := database.AutoMigrate(
		&models.Permission{},
		&models.Role{},
		&models.User{},
	)

	if migrateError != nil {
		return fmt.Errorf("error during migration: %w", migrateError)
	}

	slog.Info("Migrations completed.")

	return nil

}
