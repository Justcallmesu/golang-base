package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	cookies_service "justcallmesu.com/golang-base/internal/api/cookies"
	"justcallmesu.com/golang-base/internal/app/models"
	auth_service "justcallmesu.com/golang-base/internal/app/services/auth"
	token_service "justcallmesu.com/golang-base/internal/app/services/token"
	"justcallmesu.com/golang-base/internal/common/apperror"
	"justcallmesu.com/golang-base/internal/common/types"
	"justcallmesu.com/golang-base/internal/common/utils"
)

type AuthMiddleware struct {
	AuthService   *auth_service.Service
	JWTService    *token_service.Service
	CookieService *cookies_service.Service
}

func NewAuthMiddleware(authService *auth_service.Service, jwtService *token_service.Service, cookieService *cookies_service.Service) *AuthMiddleware {
	return &AuthMiddleware{
		AuthService:   authService,
		JWTService:    jwtService,
		CookieService: cookieService,
	}
}

func (middleware *AuthMiddleware) EnsureSessionIsValid() gin.HandlerFunc {
	return func(c *gin.Context) {

		if access, err := middleware.CookieService.AccessTokenCookie(c); err == nil {
			if claims, err := middleware.JWTService.ParseToken(access, types.AccessTokenType); err == nil {
				c.Set(utils.UserDataKey, claims)
				c.Next()
				return
			}
		}

		refreshToken, err := middleware.CookieService.RefreshTokenCookie(c)

		if err != nil || refreshToken == "" {
			middleware.CookieService.ResetTokenCookies(c)
			middleware.unauthorized(c, "")
			return
		}

		rotatedTokens, err := middleware.AuthService.RefreshTokens(c.Request.Context(), refreshToken)

		if err != nil {
			if apperror.IsKind(err, apperror.KindUnauthorized) {
				middleware.CookieService.ResetTokenCookies(c)
				middleware.unauthorized(c, "")
				return
			}
			c.Error(err)
			c.Abort()
			return
		}

		middleware.CookieService.GenerateTokenCookies(c, rotatedTokens)
		claims, err := middleware.JWTService.ParseToken(rotatedTokens.AccessToken, types.AccessTokenType)

		if err != nil {
			middleware.CookieService.ResetTokenCookies(c)
			middleware.unauthorized(c, "")
			return
		}

		c.Set(utils.UserDataKey, claims)

		c.Next()
	}
}

func (middleware *AuthMiddleware) RequirePermission(code models.PermissionCodeEnum) gin.HandlerFunc {
	return func(c *gin.Context) {
		parsedClaims, err := utils.GetUserData(c)

		if err != nil {
			middleware.unauthorized(c, "")
			return
		}

		hasPermission, err := middleware.AuthService.HasPermission(c.Request.Context(), parsedClaims.UserID, code)

		if err != nil {
			c.Error(err)
			c.Abort()
			return
		}

		if !hasPermission {
			slog.Warn("Permission Denied",
				"user_id", parsedClaims.UserID,
				"username", parsedClaims.Username,
				"code", code,
				"request_path", c.Request.URL.Path,
				"request_method", c.Request.Method,
				"ip_address", c.ClientIP(),
			)

			c.Error(apperror.Forbidden("You do not have permission to perform this action"))
			c.Abort()

			return
		}

		c.Next()
	}
}

func (middleware *AuthMiddleware) unauthorized(c *gin.Context, message string) {
	c.Error(apperror.Unauthorized(utils.GetDefaultValue(message, "unauthorized access")))
	c.Abort()
}
