package permission_service

import (
	"context"

	"justcallmesu.com/golang-base/internal/app/models"
	permission_repository "justcallmesu.com/golang-base/internal/app/repositories/permission"
)

type Service struct {
	permissionRepository *permission_repository.Repository
}

func NewService(permissionRepository *permission_repository.Repository) *Service {
	return &Service{
		permissionRepository: permissionRepository,
	}
}

func (service *Service) GetPermissions(ctx context.Context) ([]models.Permission, error) {
	return service.permissionRepository.GetPermissions(ctx)
}
