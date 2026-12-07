package userhandler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"justcallmesu.com/golang-base/internal/api/request"
	"justcallmesu.com/golang-base/internal/api/response"
	userdtos "justcallmesu.com/golang-base/internal/app/dtos/user"
	"justcallmesu.com/golang-base/internal/app/models"
	userservice "justcallmesu.com/golang-base/internal/app/services/user"
	"justcallmesu.com/golang-base/internal/common/types"
	"justcallmesu.com/golang-base/internal/common/utils"
)

type userService interface {
	GetAllUsers(ctx context.Context, queryParams *userdtos.UserQueryDto) (*types.PaginatedResponse[models.User], error)
	CreateUser(ctx context.Context, createUserDto *userdtos.CreateUserDto) (*models.User, error)
	UpdateUser(ctx context.Context, updateUserDto *userdtos.UpdateUserDto, userID, currentUserID types.UUID) (*models.User, error)
	DeleteUser(ctx context.Context, userID, currentUserID types.UUID) error
	GetUserByID(ctx context.Context, userID types.UUID) (*models.User, error)
}

// This line ensures that the Service struct implements the userService interface. If it doesn't, the code will not compile, providing a compile-time check for interface compliance.
var _ userService = (*userservice.Service)(nil)

type Handler struct {
	userService userService
}

func NewHandler(userService userService) *Handler {
	return &Handler{
		userService: userService,
	}
}

func (handler *Handler) FindAllUsers(c *gin.Context) {
	var queryParams = userdtos.UserQueryDto{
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

	paginatedResponse, err := handler.userService.GetAllUsers(c.Request.Context(), &queryParams)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("Users retrieved successfully", true, paginatedResponse))
}

func (handler *Handler) GetUserByID(c *gin.Context) {
	userID, parseError := request.ParamUUID(c, "id")

	if parseError != nil {
		c.Error(parseError)
		return
	}

	user, err := handler.userService.GetUserByID(c.Request.Context(), userID)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("User retrieved successfully", true, user))
}

func (handler *Handler) CreateUser(c *gin.Context) {
	var createUserDto userdtos.CreateUserDto

	if err := c.ShouldBindJSON(&createUserDto); err != nil {
		c.Error(request.BindError(err))
		return
	}

	user, err := handler.userService.CreateUser(c.Request.Context(), &createUserDto)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, response.NewResponse("User created successfully", true, user))
}

func (handler *Handler) UpdateUser(c *gin.Context) {
	userID, parseError := request.ParamUUID(c, "id")

	if parseError != nil {
		c.Error(parseError)
		return
	}
	var updateUserDto userdtos.UpdateUserDto

	if err := c.ShouldBindJSON(&updateUserDto); err != nil {
		c.Error(request.BindError(err))
		return
	}

	currentUser, err := utils.GetUserData(c)

	if err != nil {
		c.Error(err)
		return
	}

	user, err := handler.userService.UpdateUser(c.Request.Context(), &updateUserDto, userID, currentUser.UserID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("User updated successfully", true, user))

}

func (handler *Handler) DeleteUser(c *gin.Context) {
	userID, err := request.ParamUUID(c, "id")

	if err != nil {
		c.Error(err)
		return
	}

	currentUser, err := utils.GetUserData(c)

	if err != nil {
		c.Error(err)
		return
	}

	err = handler.userService.DeleteUser(c.Request.Context(), userID, currentUser.UserID)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("User deleted successfully", true, nil))
}
