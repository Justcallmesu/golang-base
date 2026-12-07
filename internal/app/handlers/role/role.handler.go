package role_handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"justcallmesu.com/golang-base/internal/api/request"
	"justcallmesu.com/golang-base/internal/api/response"
	role_dto "justcallmesu.com/golang-base/internal/app/dtos/role"
	"justcallmesu.com/golang-base/internal/app/models"
	role_service "justcallmesu.com/golang-base/internal/app/services/role"
	"justcallmesu.com/golang-base/internal/common/types"
	"justcallmesu.com/golang-base/internal/common/utils"
)

type roleService interface {
	GetAllRoles(ctx context.Context, queryParams *role_dto.RoleQueryDto) (*types.PaginatedResponse[models.Role], error)
	GetRoleByID(ctx context.Context, roleID types.UUID) (*models.Role, error)
	CreateRole(ctx context.Context, createRoleDto *role_dto.CreateRoleDto) (*models.Role, error)
	UpdateRole(ctx context.Context, updateRoleDto *role_dto.UpdateRoleDto, roleID types.UUID) (*models.Role, error)
	UpdateRolePermissions(ctx context.Context, roleID, currentUserID types.UUID, permissionIDs []string) (*models.Role, error)
	DeleteRole(ctx context.Context, roleID, currentUserID types.UUID) error
}

var _ roleService = (*role_service.Service)(nil)

type Handler struct {
	roleService roleService
}

func NewHandler(roleService roleService) *Handler {
	return &Handler{
		roleService: roleService,
	}
}

func (handler *Handler) FindAllRoles(c *gin.Context) {
	var queryParams = role_dto.RoleQueryDto{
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

func (handler *Handler) GetRoleById(c *gin.Context) {
	roleId, parseError := request.ParamUUID(c, "id")

	if parseError != nil {
		c.Error(parseError)
		return
	}

	role, err := handler.roleService.GetRoleByID(c.Request.Context(), roleId)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("Role retrieved successfully", true, role))
}

func (handler *Handler) CreateRole(c *gin.Context) {
	var createRoleDto role_dto.CreateRoleDto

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
	roleId, parseError := request.ParamUUID(c, "id")

	if parseError != nil {
		c.Error(parseError)
		return
	}

	var updateRoleDto role_dto.UpdateRoleDto

	if err := c.ShouldBindJSON(&updateRoleDto); err != nil {
		c.Error(request.BindError(err))
		return
	}

	role, err := handler.roleService.UpdateRole(c.Request.Context(), &updateRoleDto, roleId)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("Role updated successfully", true, role))
}

func (handler *Handler) UpdateRolePermissions(c *gin.Context) {
	roleId, parseError := request.ParamUUID(c, "id")

	if parseError != nil {
		c.Error(parseError)
		return
	}

	var updateRolePermissionsDto role_dto.UpdateRolePermissionsDto

	if err := c.ShouldBindJSON(&updateRolePermissionsDto); err != nil {
		c.Error(request.BindError(err))
		return
	}

	userData, err := utils.GetUserData(c)

	if err != nil {
		c.Error(err)
		return
	}

	role, err := handler.roleService.UpdateRolePermissions(c.Request.Context(), roleId, userData.UserID, updateRolePermissionsDto.PermissionIDs)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("Role permissions updated successfully", true, role))
}

func (handler *Handler) DeleteRole(c *gin.Context) {
	roleId, parseError := request.ParamUUID(c, "id")

	if parseError != nil {
		c.Error(parseError)
		return
	}

	userData, err := utils.GetUserData(c)

	if err != nil {
		c.Error(err)
		return
	}

	err = handler.roleService.DeleteRole(c.Request.Context(), roleId, userData.UserID)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("Role deleted successfully", true, nil))
}
