package role_service

import (
	"context"
	"slices"

	role_dto "justcallmesu.com/golang-base/internal/app/dtos/role"
	"justcallmesu.com/golang-base/internal/app/models"
	permission_repository "justcallmesu.com/golang-base/internal/app/repositories/permission"
	role_repository "justcallmesu.com/golang-base/internal/app/repositories/role"
	user_repository "justcallmesu.com/golang-base/internal/app/repositories/user"
	"justcallmesu.com/golang-base/internal/common/apperror"
	"justcallmesu.com/golang-base/internal/common/types"
)

type Service struct {
	roleRepository       *role_repository.Repository
	userRepository       *user_repository.Repository
	permissionRepository *permission_repository.Repository
}

func NewService(roleRepo *role_repository.Repository, userRepo *user_repository.Repository, permissionRepository *permission_repository.Repository) *Service {
	return &Service{
		roleRepository:       roleRepo,
		userRepository:       userRepo,
		permissionRepository: permissionRepository,
	}
}

func (service *Service) GetAllRoles(ctx context.Context, queryParams *role_dto.RoleQueryDto) (*types.PaginatedResponse[models.Role], error) {
	return service.roleRepository.FindAll(queryParams, ctx)
}

func (service *Service) GetRoleByID(ctx context.Context, roleID types.UUID) (*models.Role, error) {
	return service.roleRepository.FindByID(roleID, ctx)
}

func (service *Service) CreateRole(ctx context.Context, roleDto *role_dto.CreateRoleDto) (*models.Role, error) {
	role := roleDto.ToModel()

	err := service.roleRepository.Create(role, ctx)
	if err != nil {
		return nil, err
	}

	return role, nil
}

func (service *Service) UpdateRole(ctx context.Context, roleDto *role_dto.UpdateRoleDto, roleID types.UUID) (*models.Role, error) {
	role, err := service.roleRepository.FindByID(roleID, ctx)

	if err != nil {
		return nil, err
	}

	roleDto.ApplyTo(role)

	err = service.roleRepository.Update(role, ctx)

	if err != nil {
		return nil, err
	}

	return role, nil
}

func (service *Service) UpdateRolePermissions(ctx context.Context, roleID, userID types.UUID, permissionIDs []string) (*models.Role, error) {
	err := service.preventSelfRoleManagement(ctx, roleID, userID, "you cannot change permissions for your own role")

	if err != nil {
		return nil, err
	}

	role, err := service.roleRepository.FindByID(roleID, ctx)

	if err != nil {
		return nil, err
	}

	uniqueIDs := slices.Clone(permissionIDs)
	slices.Sort(uniqueIDs)
	uniqueIDs = slices.Compact(uniqueIDs)

	permissions, err := service.permissionRepository.FindByIDs(ctx, uniqueIDs)

	if err != nil {
		return nil, err
	}

	if len(permissions) != len(uniqueIDs) {
		return nil, apperror.BadRequest("one or more permissions not found")
	}

	err = service.roleRepository.UpdatePermissions(role, permissions, ctx)

	if err != nil {
		return nil, err
	}

	return role, nil
}

func (service *Service) DeleteRole(ctx context.Context, roleID, userID types.UUID) error {
	err := service.preventSelfRoleManagement(ctx, roleID, userID, "you cannot delete your own role")

	if err != nil {
		return err
	}

	return service.roleRepository.Delete(roleID, ctx)
}

func (service *Service) preventSelfRoleManagement(ctx context.Context, roleID, userID types.UUID, message string) error {
	currentUser, err := service.userRepository.FindUserByID(userID, ctx)

	if err != nil {
		return err
	}

	if currentUser.RoleID != nil && *currentUser.RoleID == roleID {
		return apperror.BadRequest(message)
	}

	return nil
}
