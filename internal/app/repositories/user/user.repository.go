package user_repository

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	user_dtos "justcallmesu.com/golang-base/internal/app/dtos/user"
	"justcallmesu.com/golang-base/internal/app/models"
	"justcallmesu.com/golang-base/internal/common/apperror"
	"justcallmesu.com/golang-base/internal/common/types"
	"justcallmesu.com/golang-base/internal/common/utils"
)

type Repository struct {
	database *gorm.DB
}

var userSortColumn = map[string]string{
	"createdAt":   "users.created_at",
	"username":    "username",
	"fullName":    "full_name",
	"role":        "roles.name",
	"lastLoginAt": "last_login_at",
	"email":       "email",
}

func NewRepository(database *gorm.DB) *Repository {
	return &Repository{
		database: database,
	}
}

func (repository *Repository) FindAll(ctx context.Context, queryParams *user_dtos.UserQueryDto) (*types.PaginatedResponse[models.User], error) {

	queryBuilder := repository.database.Model(&models.User{}).WithContext(ctx).Preload("Role", nil).Joins("LEFT JOIN roles on roles.id = users.role_id")
	combinedIDs := slices.Concat(queryParams.IncludeIDs, queryParams.ExcludeIDs)

	if queryParams.Search != "" {
		searchPattern := fmt.Sprintf("%%%s%%", queryParams.Search)
		queryBuilder = queryBuilder.Where("LOWER(users.username) LIKE LOWER(?) OR LOWER(roles.name) LIKE LOWER(?)", searchPattern, searchPattern)
	}

	if len(combinedIDs) > 0 {
		queryBuilder = queryBuilder.Where("users.id NOT IN ?", combinedIDs)
	}

	if queryParams.RoleID != "" {
		queryBuilder = queryBuilder.Where("users.role_id = ?", queryParams.RoleID)
	}

	if queryParams.SortBy != "" && queryParams.SortDir != "" {
		sortBy, sortDir, err := utils.ResolveSort(userSortColumn, queryParams.SortBy, queryParams.SortDir)

		if err != nil {
			return nil, err
		}

		queryBuilder = queryBuilder.Order(fmt.Sprintf("%s %s", sortBy, sortDir))
	}

	paginatedResponse, fetchError := utils.Paginate[models.User](queryBuilder, queryParams.Page, queryParams.PageSize)

	if fetchError != nil {
		return nil, repository.handleDatabaseError(fetchError)
	}

	if fetchError = utils.PrependPinnedItems(&queryParams.PaginationQueryParams, paginatedResponse, repository.database.WithContext(ctx).Preload("Role")); fetchError != nil {
		return nil, repository.handleDatabaseError(fetchError)
	}

	return paginatedResponse, nil

}

func (repository *Repository) FindUserByUsername(ctx context.Context, username string) (*models.User, error) {
	user, fetchError := gorm.G[models.User](repository.database).Where("Username = ?", username).Preload("Role", nil).Select("*").Preload("Role.Permissions", nil).First(ctx)
	if fetchError != nil {
		return nil, repository.handleDatabaseError(fetchError)
	}

	return &user, nil
}

func (repository *Repository) FindUserByID(ctx context.Context, userID types.UUID) (*models.User, error) {
	user, fetchError := gorm.G[models.User](repository.database).Preload("Role", nil).Preload("Role.Permissions", nil).Where("ID = ?", userID).First(ctx)

	if fetchError != nil {
		return nil, repository.handleDatabaseError(fetchError)
	}

	return &user, nil
}

func (repository *Repository) CreateUser(ctx context.Context, user *models.User) error {
	err := repository.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		return transaction.Omit(clause.Associations).Save(&user).Error
	})

	return repository.handleDatabaseError(err)
}

func (repository *Repository) UpdateUser(ctx context.Context, user *models.User) error {
	err := repository.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		return transaction.Omit(clause.Associations).Save(&user).Error
	})

	return repository.handleDatabaseError(err)
}

func (repository *Repository) UpdateUserPassword(ctx context.Context, user *models.User) error {
	err := repository.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		return transaction.Save(&user).Error
	})

	return repository.handleDatabaseError(err)
}

func (repository *Repository) DeleteUser(ctx context.Context, userID types.UUID) error {
	err := repository.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		return transaction.Where("ID = ?", userID).Delete(&models.User{}).Error
	})

	return repository.handleDatabaseError(err)
}

func (repository *Repository) IncrementTokenVersion(ctx context.Context, userID types.UUID) error {
	return repository.handleDatabaseError(repository.database.WithContext(ctx).Model(&models.User{}).Where("id = ?", userID).UpdateColumn("token_version", gorm.Expr("token_version + ?", 1)).Error)

}

func (repository *Repository) handleDatabaseError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return apperror.NotFound("User not found")
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return apperror.Conflict("user with the same username or email already exists")
	default:
		return apperror.Internal(err)
	}
}
