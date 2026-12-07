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

func (service *Service) ResetTokenCookies(c *gin.Context) {
	service.writeCookie(c, service.cookieConfig.RefreshTokenName, "", -1)
	service.writeCookie(c, service.cookieConfig.AccessTokenName, "", -1)
}

func (service *Service) AccessTokenCookie(c *gin.Context) (string, error) {
	return c.Cookie(service.cookieConfig.AccessTokenName)
}

func (service *Service) RefreshTokenCookie(c *gin.Context) (string, error) {
	return c.Cookie(service.cookieConfig.RefreshTokenName)
}

func (service *Service) GenerateTokenCookies(c *gin.Context, tokenCookie *cookie_dtos.TokenCookie) {
	if tokenCookie.RefreshToken != "" {
		service.writeCookie(c, service.cookieConfig.RefreshTokenName, tokenCookie.RefreshToken, int(service.cookieConfig.RefreshTokenExpiry.Seconds()))
	}

	if tokenCookie.AccessToken != "" {
		service.writeCookie(c, service.cookieConfig.AccessTokenName, tokenCookie.AccessToken, int(service.cookieConfig.AccessTokenExpiry.Seconds()))
	}
}

func (service *Service) writeCookie(c *gin.Context, name string, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		MaxAge:   maxAge,
		Path:     "/",
		HttpOnly: true,
		Secure:   service.cookieConfig.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}
