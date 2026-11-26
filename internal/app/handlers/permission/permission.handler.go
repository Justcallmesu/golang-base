package permission_handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"justcallmesu.com/golang-base/internal/api/response"
	permission_service "justcallmesu.com/golang-base/internal/app/services/permission"
)

type Handler struct {
	permissionService *permission_service.Service
}

func NewHandler(permissionService *permission_service.Service) *Handler {
	return &Handler{
		permissionService: permissionService,
	}
}

func (handler *Handler) GetPermissions(context *gin.Context) {
	permissions, err := handler.permissionService.GetPermissions(context.Request.Context())

	if err != nil {
		context.Error(err)
		return
	}

	context.JSON(http.StatusOK, response.NewResponse("Permissions successfully retrieved", true, permissions))
}
