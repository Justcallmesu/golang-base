package token_service

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"justcallmesu.com/golang-base/internal/common/apperror"
	"justcallmesu.com/golang-base/internal/common/types"
	"justcallmesu.com/golang-base/internal/config"
)

type Service struct {
	jwtConfig *config.JWTConfig
}

func NewService(configData *config.JWTConfig) *Service {
	return &Service{
		jwtConfig: configData,
	}
}

func (service *Service) GenerateToken(userId types.UUID, username string, tokenType types.TokenType, tokenVersion int) (string, error) {
	var generateError error
	var token *jwt.Token
	var signedToken, secret string
	var expiresAt *jwt.NumericDate

	switch tokenType {
	case types.AccessTokenType:
		expiresAt = jwt.NewNumericDate(time.Now().Add(service.jwtConfig.JWTAccessTokenExpiry))
		secret = service.jwtConfig.JWTAccessTokenSecret
	case types.RefreshTokenType:
		expiresAt = jwt.NewNumericDate(time.Now().Add(service.jwtConfig.JWTRefreshTokenExpiry))
		secret = service.jwtConfig.JWTRefreshTokenSecret
	default:
		return "", apperror.Internal(errors.New("invalid token type"))
	}

	claims := service.NewJwtClaims(userId, username, expiresAt.Time, tokenVersion)
	token = jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, generateError = token.SignedString([]byte(secret))

	if generateError != nil {
		return "", apperror.Internal(generateError)
	}
	return signedToken, nil
}

func (service *Service) ParseToken(tokenString string, tokenType types.TokenType) (*types.JWTClaims, error) {
	claims := &types.JWTClaims{}

	var token *jwt.Token
	var parseError error

	token, parseError = jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, apperror.Unauthorized(fmt.Sprintf("unexpected signing method: %v", token.Header["alg"]))
		}

		switch tokenType {
		case types.AccessTokenType:
			return []byte(service.jwtConfig.JWTAccessTokenSecret), nil
		case types.RefreshTokenType:
			return []byte(service.jwtConfig.JWTRefreshTokenSecret), nil
		}
		return nil, apperror.Internal(errors.New("invalid token type"))
	})

	if parseError != nil {
		if apperror.IsKind(parseError, apperror.KindInternal) {
			return nil, parseError
		}

		if errors.Is(parseError, jwt.ErrTokenExpired) {
			return nil, apperror.Unauthorized("token has expired, please relogin")
		}
		return nil, apperror.Unauthorized("invalid token")
	}

	if !token.Valid {
		return nil, apperror.Unauthorized("invalid token")
	}

	parsedClaims, ok := token.Claims.(*types.JWTClaims)
	if !ok {
		return nil, apperror.Unauthorized("invalid token")
	}

	return parsedClaims, nil
}

func (service *Service) NewJwtClaims(userId types.UUID, username string, expiresAt time.Time, tokenVersion int) *types.JWTClaims {
	return &types.JWTClaims{
		UserID:       userId,
		Username:     username,
		TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    service.jwtConfig.Issuer,
		},
	}
}
