package routes

import (
	"github.com/gin-gonic/gin"
	"justcallmesu.com/golang-base/internal/app"
	role_handler "justcallmesu.com/golang-base/internal/app/handlers/role"
	"justcallmesu.com/golang-base/internal/app/models"
)

func RoleRoutes(router *gin.RouterGroup, services *app.Services, middlewares *app.Middlewares) {

	roleRouter := router.Group("/roles")

	//Handler
	roleHandler := role_handler.NewHandler(services.RoleService)

	// Routes
	roleRouter.GET("", middlewares.AuthMiddleware.RequirePermission(models.PERMISSION_VIEW_ROLE), roleHandler.FindAllRoles)
	roleRouter.GET(":id", middlewares.AuthMiddleware.RequirePermission(models.PERMISSION_VIEW_ROLE), roleHandler.GetRoleById)
	roleRouter.POST("", middlewares.AuthMiddleware.RequirePermission(models.PERMISSION_CREATE_ROLE), roleHandler.CreateRole)
	roleRouter.PUT(":id/permissions", middlewares.AuthMiddleware.RequirePermission(models.PERMISSION_UPDATE_ROLE), roleHandler.UpdateRolePermissions)
	roleRouter.PATCH(":id", middlewares.AuthMiddleware.RequirePermission(models.PERMISSION_UPDATE_ROLE), roleHandler.UpdateRole)
	roleRouter.DELETE(":id", middlewares.AuthMiddleware.RequirePermission(models.PERMISSION_DELETE_ROLE), roleHandler.DeleteRole)
}
