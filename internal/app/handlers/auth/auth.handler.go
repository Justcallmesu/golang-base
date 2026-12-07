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
	Login(ctx context.Context, credentials *auth_dtos.LoginUser) (*cookie_dtos.TokenCookie, *models.User, *[]models.NavigationMenu, error)
	GetMe(ctx context.Context, jwtClaims *types.JWTClaims) (*models.User, *[]models.NavigationMenu, error)
	ChangePassword(ctx context.Context, changePasswordDto *auth_dtos.ChangePassword, jwtClaims *types.JWTClaims) error
	Logout(ctx context.Context, userID types.UUID) error
}

type cookieService interface {
	GenerateTokenCookies(c *gin.Context, tokens *cookie_dtos.TokenCookie)
	ResetTokenCookies(c *gin.Context)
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

func (handler *AuthHandler) Login(c *gin.Context) {
	var credentials = auth_dtos.LoginUser{}

	if bindError := c.ShouldBindJSON(&credentials); bindError != nil {
		c.Error(request.BindError(bindError))
		return
	}

	tokens, userData, navigationMenu, loginError := handler.service.Login(c.Request.Context(), &credentials)

	if loginError != nil {
		c.Error(loginError)
		if apperror.IsKind(loginError, apperror.KindUnauthorized) {
			slog.Warn("login failed", "username", credentials.Username, "ip", c.ClientIP(), "request_id", c.GetString(utils.RequestIDKey))
		}
		return
	}
	handler.cookieService.GenerateTokenCookies(c, tokens)

	c.JSON(http.StatusCreated, response.NewResponse("Login Success", true, auth_dtos.SessionResponse{
		User:           userData,
		NavigationMenu: navigationMenu,
	}))
}

func (handler *AuthHandler) Me(c *gin.Context) {

	jwtClaims, getError := utils.GetUserData(c)

	if getError != nil {
		c.Error(getError)
		return
	}

	userData, navigationMenu, getError := handler.service.GetMe(c.Request.Context(), jwtClaims)

	if getError != nil {
		c.Error(getError)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("User fetched successfully", true, auth_dtos.SessionResponse{
		User:           userData,
		NavigationMenu: navigationMenu,
	}))

}

func (handler *AuthHandler) ChangePassword(c *gin.Context) {
	userData, getError := utils.GetUserData(c)

	if getError != nil {
		c.Error(getError)
		return
	}

	var changePasswordDto auth_dtos.ChangePassword

	bindingError := c.ShouldBindJSON(&changePasswordDto)

	if bindingError != nil {
		c.Error(request.BindError(bindingError))
		return
	}

	updatePasswordError := handler.service.ChangePassword(c.Request.Context(), &changePasswordDto, userData)

	if updatePasswordError != nil {
		c.Error(updatePasswordError)
		return
	}

	c.JSON(http.StatusOK, response.NewResponse("Password Changed Successfully", true, nil))
}

func (handler *AuthHandler) Logout(c *gin.Context) {

	userData, getError := utils.GetUserData(c)

	if getError != nil {
		c.Error(getError)
		return
	}

	incrementTokenVersionError := handler.service.Logout(c.Request.Context(), userData.UserID)

	if incrementTokenVersionError != nil {
		c.Error(incrementTokenVersionError)
		return
	}

	handler.cookieService.ResetTokenCookies(c)

	c.JSON(http.StatusAccepted, response.NewResponse("Logout Success", true, nil))
}
