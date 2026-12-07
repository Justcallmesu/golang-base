package rolerepository

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	roledtos "justcallmesu.com/golang-base/internal/app/dtos/role"
	"justcallmesu.com/golang-base/internal/app/models"
	"justcallmesu.com/golang-base/internal/common/apperror"
	"justcallmesu.com/golang-base/internal/common/types"
	"justcallmesu.com/golang-base/internal/common/utils"
)

type Repository struct {
	database *gorm.DB
}

var roleSortColumn = map[string]string{"name": "roles.name", "createdAt": "roles.created_at"}

func NewRepository(database *gorm.DB) *Repository {
	return &Repository{
		database: database,
	}
}

func (repository *Repository) FindAll(ctx context.Context, queryParams *roledtos.RoleQueryDto) (*types.PaginatedResponse[models.Role], error) {

	combinedIDs := slices.Concat(queryParams.IncludeIDs, queryParams.ExcludeIDs)
	queryBuilder := repository.database.WithContext(ctx).Model(&models.Role{})

	if queryParams.Search != "" {
		searchPattern := fmt.Sprintf("%%%s%%", queryParams.Search)
		queryBuilder = queryBuilder.Where("LOWER(name) LIKE LOWER(?)", searchPattern)
	}

	if len(combinedIDs) > 0 {
		queryBuilder = queryBuilder.Where("id NOT IN ?", combinedIDs)
	}

	if queryParams.SortBy != "" && queryParams.SortDir != "" {
		sortBy, sortDir, err := utils.ResolveSort(roleSortColumn, queryParams.SortBy, queryParams.SortDir)
		if err != nil {
			return nil, err
		}
		queryBuilder = queryBuilder.Order(fmt.Sprintf("%s %s", sortBy, sortDir))
	}

	paginatedResponse, fetchError := utils.Paginate[models.Role](queryBuilder, queryParams.Page, queryParams.PageSize)

	if fetchError != nil {
		return nil, repository.handleDatabaseError(fetchError)
	}

	if fetchError = utils.PrependPinnedItems(&queryParams.PaginationQueryParams, paginatedResponse, repository.database.WithContext(ctx)); fetchError != nil {
		return nil, repository.handleDatabaseError(fetchError)
	}

	return paginatedResponse, nil
}

func (repository *Repository) FindByID(ctx context.Context, roleID types.UUID) (*models.Role, error) {
	role, fetchError := gorm.G[models.Role](repository.database).Preload("Permissions", nil).Where("ID = ?", roleID).First(ctx)

	if fetchError != nil {
		return nil, repository.handleDatabaseError(fetchError)
	}

	return &role, nil
}

func (repository *Repository) Create(ctx context.Context, role *models.Role) error {
	err := repository.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		return transaction.Omit(clause.Associations).Create(&role).Error
	})

	return repository.handleDatabaseError(err)
}

func (repository *Repository) Update(ctx context.Context, role *models.Role) error {
	err := repository.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		return transaction.Omit(clause.Associations).Save(&role).Error
	})

	return repository.handleDatabaseError(err)
}

func (repository *Repository) UpdatePermissions(ctx context.Context, role *models.Role, permissions []models.Permission) error {
	return repository.handleDatabaseError(repository.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		return transaction.Model(role).Association("Permissions").Replace(permissions)
	}))
}

func (repository *Repository) Delete(ctx context.Context, roleID types.UUID) error {
	err := repository.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		result := transaction.Where("ID = ?", roleID).Delete(&models.Role{})

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		return nil
	})

	return repository.handleDatabaseError(err)
}

func (repository *Repository) handleDatabaseError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return apperror.NotFound("Role not found")
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return apperror.Conflict("Role with the same name already exists")
	}

	return apperror.Internal(err)
}
