package permission_repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"justcallmesu.com/golang-base/internal/app/models"
	"justcallmesu.com/golang-base/internal/common/apperror"
)

type Repository struct {
	database *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		database: db,
	}
}

func (repository *Repository) FindAll(ctx context.Context) ([]models.Permission, error) {
	var permissions []models.Permission
	err := repository.database.WithContext(ctx).Order(`"group", code`).Find(&permissions).Error

	if err != nil {
		return nil, err
	}
	return permissions, nil
}

func (repository *Repository) FindByIDs(ctx context.Context, ids []string) ([]models.Permission, error) {
	var permissions []models.Permission

	err := repository.database.WithContext(ctx).Where("id IN ?", ids).Find(&permissions).Error

	if err != nil {
		return nil, err
	}

	return permissions, nil
}

func (repository *Repository) HandleDatabaseError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return apperror.NotFound("permission not found")
	default:
		return apperror.Internal(err)
	}
}
