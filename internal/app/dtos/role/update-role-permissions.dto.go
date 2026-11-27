package role_dto

type UpdateRolePermissionsDto struct {
	PermissionIDs []string `json:"permissionIds" binding:"required,max=100,dive,uuid"` // max bounds the request size; raise it if the permission catalog approaches 100.
}
