package role_dto

import (
	"justcallmesu.com/golang-base/internal/app/models"
	"justcallmesu.com/golang-base/internal/common/utils"
)

type UpdateRoleDto struct {
	Name        *string `json:"name" binding:"omitempty,min=2,max=50"`
	Description *string `json:"description" binding:"omitempty,max=255"`
}

func (dto *UpdateRoleDto) ApplyTo(roleData *models.Role) {
	utils.SetIfPresent(&roleData.Name, dto.Name)
	utils.SetIfPresent(&roleData.Description, dto.Description)
}
