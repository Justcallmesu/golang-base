package roleservice

import (
	"context"
	"slices"

	roledtos "justcallmesu.com/golang-base/internal/app/dtos/role"
	"justcallmesu.com/golang-base/internal/app/models"
	permissionrepository "justcallmesu.com/golang-base/internal/app/repositories/permission"
	rolerepository "justcallmesu.com/golang-base/internal/app/repositories/role"
	userrepository "justcallmesu.com/golang-base/internal/app/repositories/user"
	"justcallmesu.com/golang-base/internal/common/apperror"
	"justcallmesu.com/golang-base/internal/common/types"
)

type Service struct {
	roleRepository       *rolerepository.Repository
	userRepository       *userrepository.Repository
	permissionRepository *permissionrepository.Repository
}

func NewService(roleRepo *rolerepository.Repository, userRepo *userrepository.Repository, permissionRepository *permissionrepository.Repository) *Service {
	return &Service{
		roleRepository:       roleRepo,
		userRepository:       userRepo,
		permissionRepository: permissionRepository,
	}
}

func (service *Service) GetAllRoles(ctx context.Context, queryParams *roledtos.RoleQueryDto) (*types.PaginatedResponse[models.Role], error) {
	return service.roleRepository.FindAll(ctx, queryParams)
}

func (service *Service) GetRoleByID(ctx context.Context, roleID types.UUID) (*models.Role, error) {
	return service.roleRepository.FindByID(ctx, roleID)
}

func (service *Service) CreateRole(ctx context.Context, roleDto *roledtos.CreateRoleDto) (*models.Role, error) {
	role := roleDto.ToModel()

	err := service.roleRepository.Create(ctx, role)
	if err != nil {
		return nil, err
	}

	return role, nil
}

func (service *Service) UpdateRole(ctx context.Context, roleDto *roledtos.UpdateRoleDto, roleID types.UUID) (*models.Role, error) {
	role, err := service.roleRepository.FindByID(ctx, roleID)

	if err != nil {
		return nil, err
	}

	roleDto.ApplyTo(role)

	err = service.roleRepository.Update(ctx, role)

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

	role, err := service.roleRepository.FindByID(ctx, roleID)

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

	err = service.roleRepository.UpdatePermissions(ctx, role, permissions)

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

	return service.roleRepository.Delete(ctx, roleID)
}

func (service *Service) preventSelfRoleManagement(ctx context.Context, roleID, userID types.UUID, message string) error {
	currentUser, err := service.userRepository.FindUserByID(ctx, userID)

	if err != nil {
		return err
	}

	if currentUser.RoleID != nil && *currentUser.RoleID == roleID {
		return apperror.BadRequest(message)
	}

	return nil
}
