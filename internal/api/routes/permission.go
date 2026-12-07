package routes

import (
	"github.com/gin-gonic/gin"
	"justcallmesu.com/golang-base/internal/app"
	permissionhandler "justcallmesu.com/golang-base/internal/app/handlers/permission"
	"justcallmesu.com/golang-base/internal/app/models"
)

func PermissionRoutes(router *gin.RouterGroup, services *app.Services, middlewares *app.Middlewares) {
	permissionRouter := router.Group("/permissions")

	handler := permissionhandler.NewHandler(services.PermissionService)

	permissionRouter.GET("", middlewares.AuthMiddleware.RequirePermission(models.PERMISSION_VIEW_ROLE), handler.GetPermissions)
}
