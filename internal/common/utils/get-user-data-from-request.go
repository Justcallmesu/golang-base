package utils

import (
	"errors"

	"github.com/gin-gonic/gin"
	"justcallmesu.com/golang-base/internal/common/apperror"
	"justcallmesu.com/golang-base/internal/common/types"
)

func GetUserData(context *gin.Context) (*types.JWTClaims, error) {
	claims, isExist := context.Get(UserDataKey)

	if !isExist || claims == nil {
		return nil, apperror.Internal(errors.New("user claims missing, is the auth middleware applied?"))
	}

	parsedClaims, ok := claims.(*types.JWTClaims)

	if !ok {
		return nil, apperror.Internal(errors.New("user claims invalid type, is the auth middleware type correct?"))
	}

	return parsedClaims, nil
}
