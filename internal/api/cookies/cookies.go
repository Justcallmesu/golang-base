package cookies

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	cookie_dtos "justcallmesu.com/golang-base/internal/app/dtos/cookie"
)

type Service struct {
	refreshTokenExpiration time.Duration
	accessTokenExpiration  time.Duration

	RefreshTokenName string
	AccessTokenName  string

	secureCookies bool
}

func NewService() (*Service, error) {
	refreshTokenExpiration, err := strconv.ParseInt(os.Getenv("COOKIE_REFRESH_EXPIRATION"), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid COOKIE_REFRESH_EXPIRATION value: %w", err)
	}

	accessTokenExpiration, err := strconv.ParseInt(os.Getenv("COOKIE_ACCESS_EXPIRATION"), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid COOKIE_ACCESS_EXPIRATION value: %w", err)
	}

	refreshTokenName := os.Getenv("COOKIE_REFRESH_TOKEN")
	if refreshTokenName == "" {
		return nil, fmt.Errorf("environment variable COOKIE_REFRESH_TOKEN is not set")
	}

	accessTokenName := os.Getenv("COOKIE_ACCESS_TOKEN")
	if accessTokenName == "" {
		return nil, fmt.Errorf("environment variable COOKIE_ACCESS_TOKEN is not set")
	}

	return &Service{
		refreshTokenExpiration: time.Duration(refreshTokenExpiration) * time.Hour,
		accessTokenExpiration:  time.Duration(accessTokenExpiration) * time.Minute,
		RefreshTokenName:       os.Getenv("COOKIE_REFRESH_TOKEN"),
		AccessTokenName:        os.Getenv("COOKIE_ACCESS_TOKEN"),
		secureCookies:          os.Getenv("APP_ENV") != "development",
	}, nil
}

func (service *Service) ResetTokenCookies(context *gin.Context) {
	service.writeCookie(context, service.RefreshTokenName, "", -1)
	service.writeCookie(context, service.AccessTokenName, "", -1)
}

func (service *Service) GenerateTokenCookies(context *gin.Context, tokenCookie *cookie_dtos.TokenCookie) {
	if tokenCookie.RefreshToken != "" {
		service.writeCookie(context, service.RefreshTokenName, tokenCookie.RefreshToken, int(service.refreshTokenExpiration.Seconds()))
	}

	if tokenCookie.AccessToken != "" {
		service.writeCookie(context, service.AccessTokenName, tokenCookie.AccessToken, int(service.accessTokenExpiration.Seconds()))
	}
}

func (service *Service) writeCookie(context *gin.Context, name string, value string, maxAge int) {
	http.SetCookie(context.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		MaxAge:   maxAge,
		Path:     "/",
		HttpOnly: true,
		Secure:   service.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}
