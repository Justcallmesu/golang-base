package cookies

import (
	"net/http"

	"github.com/gin-gonic/gin"
	cookie_dtos "justcallmesu.com/golang-base/internal/app/dtos/cookie"
	"justcallmesu.com/golang-base/internal/config"
)

type Service struct {
	cookieConfig *config.CookieConfig
}

func NewService(cookieConfig *config.CookieConfig) *Service {
	return &Service{cookieConfig: cookieConfig}
}

func (service *Service) ResetTokenCookies(context *gin.Context) {
	service.writeCookie(context, service.cookieConfig.RefreshTokenName, "", -1)
	service.writeCookie(context, service.cookieConfig.AccessTokenName, "", -1)
}

func (service *Service) AccessTokenCookie(context *gin.Context) (string, error) {
	return context.Cookie(service.cookieConfig.AccessTokenName)
}

func (service *Service) RefreshTokenCookie(context *gin.Context) (string, error) {
	return context.Cookie(service.cookieConfig.RefreshTokenName)
}

func (service *Service) GenerateTokenCookies(context *gin.Context, tokenCookie *cookie_dtos.TokenCookie) {
	if tokenCookie.RefreshToken != "" {
		service.writeCookie(context, service.cookieConfig.RefreshTokenName, tokenCookie.RefreshToken, int(service.cookieConfig.RefreshTokenExpiry.Seconds()))
	}

	if tokenCookie.AccessToken != "" {
		service.writeCookie(context, service.cookieConfig.AccessTokenName, tokenCookie.AccessToken, int(service.cookieConfig.AccessTokenExpiry.Seconds()))
	}
}

func (service *Service) writeCookie(context *gin.Context, name string, value string, maxAge int) {
	http.SetCookie(context.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		MaxAge:   maxAge,
		Path:     "/",
		HttpOnly: true,
		Secure:   service.cookieConfig.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}
