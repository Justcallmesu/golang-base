package rolehandler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"justcallmesu.com/golang-base/internal/api/request"
	"justcallmesu.com/golang-base/internal/api/response"
	roledtos "justcallmesu.com/golang-base/internal/app/dtos/role"
	"justcallmesu.com/golang-base/internal/app/models"
	roleservice "justcallmesu.com/golang-base/internal/app/services/role"
	"justcallmesu.com/golang-base/internal/common/types"
	"justcallmesu.com/golang-base/internal/common/utils"
)

type roleService interface {
	GetAllRoles(ctx context.Context, queryParams *roledtos.RoleQueryDto) (*types.PaginatedResponse[models.Role], error)
	GetRoleByID(ctx context.Context, roleID types.UUID) (*models.Role, error)
	CreateRole(ctx context.Context, createRoleDto *roledtos.CreateRoleDto) (*models.Role, error)
	UpdateRole(ctx context.Context, updateRoleDto *roledtos.UpdateRoleDto, roleID types.UUID) (*models.Role, error)
	UpdateRolePermissions(ctx context.Context, roleID, currentUserID types.UUID, permissionIDs []string) (*models.Role, error)
	DeleteRole(ctx context.Context, roleID, currentUserID types.UUID) error
}

var _ roleService = (*roleservice.Service)(nil)

type Handler struct {
	roleService roleService
}

func NewHandler(roleService roleService) *Handler {
	return &Handler{
		roleService: roleService,
	}
}

func (handler *Handler) FindAllRoles(c *gin.Context) {
	var queryParams = roledtos.RoleQueryDto{
		PaginationQueryParams: types.NewPaginationQueryParams(),
	}

	if err := c.ShouldBindQuery(&queryParams); err != nil {
		c.Error(request.BindError(err))
		return
	}

	if err := queryParams.ValidateIDFilters(); err != nil {
		c.Error(err)
		return
	}

	paginatedResponse, err := handler.roleService.GetAllRoles(c.Request.Context(), &queryParams)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("Roles retrieved successfully", true, paginatedResponse))
}

func (handler *Handler) GetRoleByID(c *gin.Context) {
	roleID, parseError := request.ParamUUID(c, "id")

	if parseError != nil {
		c.Error(parseError)
		return
	}

	role, err := handler.roleService.GetRoleByID(c.Request.Context(), roleID)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("Role retrieved successfully", true, role))
}

func (handler *Handler) CreateRole(c *gin.Context) {
	var createRoleDto roledtos.CreateRoleDto

	if err := c.ShouldBindJSON(&createRoleDto); err != nil {
		c.Error(request.BindError(err))
		return
	}

	role, err := handler.roleService.CreateRole(c.Request.Context(), &createRoleDto)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, response.NewResponse("Role created successfully", true, role))
}

func (handler *Handler) UpdateRole(c *gin.Context) {
	roleID, parseError := request.ParamUUID(c, "id")

	if parseError != nil {
		c.Error(parseError)
		return
	}

	var updateRoleDto roledtos.UpdateRoleDto

	if err := c.ShouldBindJSON(&updateRoleDto); err != nil {
		c.Error(request.BindError(err))
		return
	}

	role, err := handler.roleService.UpdateRole(c.Request.Context(), &updateRoleDto, roleID)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("Role updated successfully", true, role))
}

func (handler *Handler) UpdateRolePermissions(c *gin.Context) {
	roleID, parseError := request.ParamUUID(c, "id")

	if parseError != nil {
		c.Error(parseError)
		return
	}

	var updateRolePermissionsDto roledtos.UpdateRolePermissionsDto

	if err := c.ShouldBindJSON(&updateRolePermissionsDto); err != nil {
		c.Error(request.BindError(err))
		return
	}

	userData, err := utils.GetUserData(c)

	if err != nil {
		c.Error(err)
		return
	}

	role, err := handler.roleService.UpdateRolePermissions(c.Request.Context(), roleID, userData.UserID, updateRolePermissionsDto.PermissionIDs)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("Role permissions updated successfully", true, role))
}

func (handler *Handler) DeleteRole(c *gin.Context) {
	roleID, parseError := request.ParamUUID(c, "id")

	if parseError != nil {
		c.Error(parseError)
		return
	}

	userData, err := utils.GetUserData(c)

	if err != nil {
		c.Error(err)
		return
	}

	err = handler.roleService.DeleteRole(c.Request.Context(), roleID, userData.UserID)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("Role deleted successfully", true, nil))
}
