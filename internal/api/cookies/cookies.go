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
		secureCookies:          os.Getenv("APP_ENV") != "development", // Set to true if not in development environment
	}, nil
}

func (service *Service) ResetTokenCookies(context *gin.Context) {
	http.SetCookie(context.Writer, &http.Cookie{
		Name:     service.RefreshTokenName,
		Value:    "",
		MaxAge:   -1,
		Path:     "/",
		HttpOnly: true,
		Secure:   service.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(context.Writer, &http.Cookie{
		Name:     service.AccessTokenName,
		Value:    "",
		MaxAge:   -1,
		Path:     "/",
		HttpOnly: true,
		Secure:   service.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})

}

func (service *Service) GenerateTokenCookies(context *gin.Context, tokenCookie *cookie_dtos.TokenCookie) {

	if tokenCookie.RefreshToken != "" {
		http.SetCookie(context.Writer, &http.Cookie{
			Name:     service.RefreshTokenName,
			Value:    tokenCookie.RefreshToken,
			MaxAge:   int(service.refreshTokenExpiration.Seconds()),
			Path:     "/",
			HttpOnly: true,
			Secure:   service.secureCookies,
			SameSite: http.SameSiteLaxMode,
		})
	}

	if tokenCookie.AccessToken != "" {
		http.SetCookie(context.Writer, &http.Cookie{
			Name:     service.AccessTokenName,
			Value:    tokenCookie.AccessToken,
			MaxAge:   int(service.accessTokenExpiration.Seconds()),
			Path:     "/",
			HttpOnly: true,
			Secure:   service.secureCookies,
			SameSite: http.SameSiteLaxMode,
		})
	}
}
