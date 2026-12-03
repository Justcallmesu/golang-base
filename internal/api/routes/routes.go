package routes

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"justcallmesu.com/golang-base/internal/api/response"
	"justcallmesu.com/golang-base/internal/app"
	"justcallmesu.com/golang-base/internal/common/apperror"
)

type databasePinger interface {
	PingContext(ttx context.Context) error
}

func SetupRoutes(ginEngine *gin.Engine,
	repositories *app.Repositories,
	services *app.Services,
	middlewares *app.Middlewares,
	databaseConnection databasePinger,
	version string,
) {

	uptime := time.Now()

	// Index Route
	ginEngine.GET("/", func(context *gin.Context) {
		context.JSON(http.StatusOK, response.NewResponse("🚀 Server up and running, for server health checking use /health", true, nil))
	})

	ginEngine.GET("/health", func(ginContext *gin.Context) {
		responseBody := struct {
			DatabaseStatus string `json:"databaseStatus"`
			Uptime         string `json:"uptime"`
			Version        string `json:"version"`
			StartTime      string `json:"startTime"`
		}{
			DatabaseStatus: "healthy",
			Uptime:         fmt.Sprintf("%v", time.Since(uptime).Round(time.Second).String()),
			StartTime:      uptime.Format(time.RFC3339),
			Version:        version,
		}
		success := true
		status := http.StatusOK
		message := "Server is up and running"

		pingContext, cancel := context.WithTimeout(ginContext.Request.Context(), 2*time.Second)
		defer cancel()

		if err := databaseConnection.PingContext(pingContext); err != nil {
			slog.Error("Database ping failed", "error", err)
			status = http.StatusServiceUnavailable
			message = "Service Unavailable: Database connection failed"
			responseBody.DatabaseStatus = "down"
			success = false
		}

		ginContext.JSON(status, response.NewResponse(message, success, responseBody))
	})

	apiRoutes := ginEngine.Group("/api")
	v1Routes := apiRoutes.Group("/v1")

	AuthRoutes(v1Routes, services, middlewares)
	v1Routes.Use(middlewares.AuthMiddleware.EnsureSessionIsValid())
	UserRoutes(v1Routes, services, middlewares)
	RoleRoutes(v1Routes, services, middlewares)
	PermissionRoutes(v1Routes, services, middlewares)

	ginEngine.NoRoute(func(context *gin.Context) {
		context.Error(apperror.NotFound("Route not found"))
	})
}
