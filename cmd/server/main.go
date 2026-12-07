package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"reflect"
	"strings"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"justcallmesu.com/golang-base/internal/api/middleware"
	"justcallmesu.com/golang-base/internal/api/routes"
	"justcallmesu.com/golang-base/internal/app"
	"justcallmesu.com/golang-base/internal/common/logger"
	"justcallmesu.com/golang-base/internal/config"
	"justcallmesu.com/golang-base/internal/database"
)

var Version = "dev" // This will be set during build time using ldflags

func main() {
	os.Exit(run())
}

func run() int {
	configData, configError := config.LoadConfig()

	if configError != nil {
		slog.Error("Error loading configuration", "error", configError)
		return 1
	}

	slog.SetDefault(logger.New(configData.AppEnv))

	slog.Info("Starting server", "port", configData.AppPort, "env", configData.AppEnv, "version", Version, "corsOrigins", configData.CORSAllowedOrigins)

	// Initialize Gin engine and database connection
	Engine := gin.New()
	if err := Engine.SetTrustedProxies(nil); err != nil {
		slog.Error("Error setting trusted proxies", "error", err)
		return 1
	}

	Engine.Use(gin.Recovery())
	Engine.Use(middleware.SecurityHeaders())
	Engine.Use(middleware.RequestLogger(middleware.LoggerConfig{
		LogBody:      configData.AppEnv == "development",
		MaxBodyBytes: 4 << 10,
		SkipPaths:    map[string]struct{}{"/health": {}},
		Pretty:       configData.AppEnv == "development",
	}))
	Engine.Use(cors.New(
		cors.Config{
			AllowOrigins:     configData.CORSAllowedOrigins,
			AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
			ExposeHeaders:    []string{"Content-Length", "Content-Type"},
			AllowCredentials: true,
			AllowFiles:       true,
			AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
			MaxAge:           12 * time.Hour,
		},
	))

	Engine.Use(middleware.ErrorHandler())

	databaseConnection, databaseError := database.InitConnection(configData.DatabaseConfig)

	if databaseError != nil {
		slog.Error("Error initializing database connection", "error", databaseError)
		return 1
	}
	databaseInstance, databaseError := databaseConnection.DB()

	if databaseError != nil {
		slog.Error("Error getting database instance", "error", databaseError)
		return 1
	}

	defer func() {
		if err := database.CloseConnection(databaseConnection); err != nil {
			slog.Error("Error closing database connection", "error", err)
		}
	}()

	// Perform database migration if enabled
	if configData.SyncOnStart {
		migrationError := database.Migrations(context.Background(), databaseConnection, "up")
		if migrationError != nil {
			slog.Error("Database migration failed", "error", migrationError)
			return 1
		}
		slog.Info("Database migration completed successfully.")
	}

	// Initialize Modules
	var repositories = app.NewRepositories(databaseConnection)
	var services, serviceError = app.NewServices(repositories, configData)

	if serviceError != nil {
		slog.Error("Invalid Configuration", "error", serviceError)
		return 1
	}

	var middlewares = app.NewMiddlewares(services)

	// Cors
	routes.SetupRoutes(Engine, repositories, services, middlewares, databaseInstance, Version)

	// Validator

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(field reflect.StructField) string {
			name := strings.SplitN(field.Tag.Get("form"), ",", 2)[0]

			if name == "" {
				name = strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
			}

			if name == "-" {
				return ""
			}
			return name
		})

	}

	// Setup Routes
	serverInstance := &http.Server{
		Addr:              fmt.Sprintf(":%s", configData.AppPort),
		Handler:           Engine, // Gin Engine As Handler
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Stop Signal
	ctx, stopSignal := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignal()

	// Port Listener
	listener, err := net.Listen("tcp", serverInstance.Addr)

	if err != nil {
		slog.Error("Cannot bind port", "addr", serverInstance.Addr, "error", err)
		return 1
	}

	slog.Info("Server listening", "addr", listener.Addr().String())

	serverError := make(chan error, 1)

	go func() {
		if err := serverInstance.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverError <- err
		}
	}()

	exitCode := 0

	select {
	case <-ctx.Done():
		slog.Info("Received shutdown signal")
	case err := <-serverError:
		slog.Error("Server error", "error", err)
		exitCode = 1
	}

	shutdownContext, shutdownCancel := context.WithTimeout(context.Background(), 8*time.Second)

	defer shutdownCancel()

	if err := serverInstance.Shutdown(shutdownContext); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}

	slog.Info("Server exited", "exitCode", exitCode)
	return exitCode
}
