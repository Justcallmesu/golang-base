package user_handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"justcallmesu.com/golang-base/internal/api/request"
	"justcallmesu.com/golang-base/internal/api/response"
	user_dtos "justcallmesu.com/golang-base/internal/app/dtos/user"
	"justcallmesu.com/golang-base/internal/app/models"
	user_service "justcallmesu.com/golang-base/internal/app/services/user"
	"justcallmesu.com/golang-base/internal/common/types"
	"justcallmesu.com/golang-base/internal/common/utils"
)

type userService interface {
	GetAllUsers(context context.Context, queryParams *user_dtos.UserQueryDto) (*types.PaginatedResponse[models.User], error)
	CreateUser(context context.Context, createUserDto *user_dtos.CreateUserDto) (*models.User, error)
	UpdateUser(context context.Context, updateUserDto *user_dtos.UpdateUserDto, userID, currentUserID types.UUID) (*models.User, error)
	DeleteUser(context context.Context, userID, currentUserID types.UUID) error
	GetUserByID(context context.Context, userID types.UUID) (*models.User, error)
}

// This line ensures that the Service struct implements the userService interface. If it doesn't, the code will not compile, providing a compile-time check for interface compliance.
var _ userService = (*user_service.Service)(nil)

type Handler struct {
	userService userService
}

func NewHandler(userService userService) *Handler {
	return &Handler{
		userService: userService,
	}
}

func (handler *Handler) FindAllUsers(context *gin.Context) {
	var queryParams = user_dtos.UserQueryDto{
		PaginationQueryParams: types.NewPaginationQueryParams(),
	}

	if err := context.ShouldBindQuery(&queryParams); err != nil {
		context.Error(request.BindError(err))
		return
	}

	if err := queryParams.ValidateIDFilters(); err != nil {
		context.Error(err)
		return
	}

	paginatedResponse, err := handler.userService.GetAllUsers(context.Request.Context(), &queryParams)

	if err != nil {
		context.Error(err)
		return
	}

	context.JSON(http.StatusOK, response.NewResponse("Users retrieved successfully", true, paginatedResponse))
}

func (handler *Handler) GetUserById(context *gin.Context) {
	userId, parseError := request.ParamUUID(context, "id")

	if parseError != nil {
		context.Error(parseError)
		return
	}

	user, err := handler.userService.GetUserByID(context.Request.Context(), userId)

	if err != nil {
		context.Error(err)
		return
	}

	context.JSON(http.StatusOK, response.NewResponse("User retrieved successfully", true, user))
}

func (handler *Handler) CreateUser(context *gin.Context) {
	var createUserDto user_dtos.CreateUserDto

	if err := context.ShouldBindJSON(&createUserDto); err != nil {
		context.Error(request.BindError(err))
		return
	}

	user, err := handler.userService.CreateUser(context.Request.Context(), &createUserDto)

	if err != nil {
		context.Error(err)
		return
	}

	context.JSON(http.StatusCreated, response.NewResponse("User created successfully", true, user))
}

func (handler *Handler) UpdateUser(context *gin.Context) {
	userId, parseError := request.ParamUUID(context, "id")

	if parseError != nil {
		context.Error(parseError)
		return
	}
	var updateUserDto user_dtos.UpdateUserDto

	if err := context.ShouldBindJSON(&updateUserDto); err != nil {
		context.Error(request.BindError(err))
		return
	}

	currentUser, err := utils.GetUserData(context)

	if err != nil {
		context.Error(err)
		return
	}

	user, err := handler.userService.UpdateUser(context.Request.Context(), &updateUserDto, userId, currentUser.UserID)
	if err != nil {
		context.Error(err)
		return
	}

	context.JSON(http.StatusOK, response.NewResponse("User updated successfully", true, user))

}

func (handler *Handler) DeleteUser(context *gin.Context) {
	userId, err := request.ParamUUID(context, "id")

	if err != nil {
		context.Error(err)
		return
	}

	currentUser, err := utils.GetUserData(context)

	if err != nil {
		context.Error(err)
		return
	}

	err = handler.userService.DeleteUser(context.Request.Context(), userId, currentUser.UserID)

	if err != nil {
		context.Error(err)
		return
	}

	context.JSON(http.StatusOK, response.NewResponse("User deleted successfully", true, nil))
}
