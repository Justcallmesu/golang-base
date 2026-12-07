package auth_handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	cookies_service "justcallmesu.com/golang-base/internal/api/cookies"
	"justcallmesu.com/golang-base/internal/api/request"
	"justcallmesu.com/golang-base/internal/api/response"
	auth_dtos "justcallmesu.com/golang-base/internal/app/dtos/auth"
	cookie_dtos "justcallmesu.com/golang-base/internal/app/dtos/cookie"
	"justcallmesu.com/golang-base/internal/app/models"
	auth_service "justcallmesu.com/golang-base/internal/app/services/auth"
	"justcallmesu.com/golang-base/internal/common/apperror"
	"justcallmesu.com/golang-base/internal/common/types"
	"justcallmesu.com/golang-base/internal/common/utils"
)

type authService interface {
	Login(context context.Context, credentials *auth_dtos.LoginUser) (*cookie_dtos.TokenCookie, *models.User, *[]models.NavigationMenu, error)
	GetMe(context context.Context, jwtClaims *types.JWTClaims) (*models.User, *[]models.NavigationMenu, error)
	ChangePassword(context context.Context, changePasswordDto *auth_dtos.ChangePassword, jwtClaims *types.JWTClaims) error
	Logout(context context.Context, userID types.UUID) error
}

type cookieService interface {
	GenerateTokenCookies(context *gin.Context, tokens *cookie_dtos.TokenCookie)
	ResetTokenCookies(context *gin.Context)
}

var _ authService = (*auth_service.Service)(nil)
var _ cookieService = (*cookies_service.Service)(nil)

type AuthHandler struct {
	service       authService
	cookieService cookieService
}

func NewAuthHandler(authService authService, cookieService cookieService) *AuthHandler {
	return &AuthHandler{
		service:       authService,
		cookieService: cookieService,
	}
}

func (handler *AuthHandler) Login(context *gin.Context) {
	var credentials = auth_dtos.LoginUser{}

	if bindError := context.ShouldBindJSON(&credentials); bindError != nil {
		context.Error(request.BindError(bindError))
		return
	}

	tokens, userData, navigationMenu, loginError := handler.service.Login(context.Request.Context(), &credentials)

	if loginError != nil {
		context.Error(loginError)
		if apperror.IsKind(loginError, apperror.KindUnauthorized) {
			slog.Warn("login failed", "username", credentials.Username, "ip", context.ClientIP(), "request_id", context.GetString(utils.RequestIDKey))
		}
		return
	}
	handler.cookieService.GenerateTokenCookies(context, tokens)

	context.JSON(http.StatusCreated, response.NewResponse("Login Success", true, auth_dtos.SessionResponse{
		User:           userData,
		NavigationMenu: navigationMenu,
	}))
}

func (handler *AuthHandler) Me(context *gin.Context) {

	jwtClaims, getError := utils.GetUserData(context)

	if getError != nil {
		context.Error(getError)
		return
	}

	userData, navigationMenu, getError := handler.service.GetMe(context.Request.Context(), jwtClaims)

	if getError != nil {
		context.Error(getError)
		return
	}

	context.JSON(http.StatusOK, response.NewResponse("User fetched successfully", true, auth_dtos.SessionResponse{
		User:           userData,
		NavigationMenu: navigationMenu,
	}))

}

func (handler *AuthHandler) ChangePassword(context *gin.Context) {
	userData, getError := utils.GetUserData(context)

	if getError != nil {
		context.Error(getError)
		return
	}

	var changePasswordDto auth_dtos.ChangePassword

	bindingError := context.ShouldBindJSON(&changePasswordDto)

	if bindingError != nil {
		context.Error(request.BindError(bindingError))
		return
	}

	updatePasswordError := handler.service.ChangePassword(context.Request.Context(), &changePasswordDto, userData)

	if updatePasswordError != nil {
		context.Error(updatePasswordError)
		return
	}

	context.JSON(http.StatusOK, response.NewResponse("Password Changed Successfully", true, nil))
}

func (handler *AuthHandler) Logout(context *gin.Context) {

	userData, getError := utils.GetUserData(context)

	if getError != nil {
		context.Error(getError)
		return
	}

	incrementTokenVersionError := handler.service.Logout(context.Request.Context(), userData.UserID)

	if incrementTokenVersionError != nil {
		context.Error(incrementTokenVersionError)
		return
	}

	handler.cookieService.ResetTokenCookies(context)

	context.JSON(http.StatusAccepted, response.NewResponse("Logout Success", true, nil))
}
