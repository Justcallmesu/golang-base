package models

import (
	"justcallmesu.com/golang-base/internal/common/types"
)

type Role struct {
	types.BaseModel
	Name        string       `gorm:"unique;not null;index" json:"name"`
	Description string       `json:"description,omitempty" `
	Permissions []Permission `json:"permissions,omitempty" gorm:"many2many:role_permissions;constraint:OnDelete:CASCADE"`
}

func (role *Role) HasPermission(code PermissionCodeEnum) bool {
	for _, permission := range role.Permissions {
		if permission.Code == code {
			return true
		}
	}
	return false
}
