package permissionhandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"justcallmesu.com/golang-base/internal/api/response"
	permissionservice "justcallmesu.com/golang-base/internal/app/services/permission"
)

type Handler struct {
	permissionService *permissionservice.Service
}

func NewHandler(permissionService *permissionservice.Service) *Handler {
	return &Handler{
		permissionService: permissionService,
	}
}

func (handler *Handler) GetPermissions(c *gin.Context) {
	permissions, err := handler.permissionService.GetPermissions(c.Request.Context())

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("Permissions successfully retrieved", true, permissions))
}
