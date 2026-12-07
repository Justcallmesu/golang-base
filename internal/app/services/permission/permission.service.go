package permissionservice

import (
	"context"

	"justcallmesu.com/golang-base/internal/app/models"
	permissionrepository "justcallmesu.com/golang-base/internal/app/repositories/permission"
)

type Service struct {
	permissionRepository *permissionrepository.Repository
}

func NewService(permissionRepository *permissionrepository.Repository) *Service {
	return &Service{
		permissionRepository: permissionRepository,
	}
}

func (service *Service) GetPermissions(ctx context.Context) ([]models.Permission, error) {
	return service.permissionRepository.FindAll(ctx)
}
