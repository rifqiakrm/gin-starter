package entity

import (
	"github.com/google/uuid"

	commonEntity "gin-starter/entity"
)

const (
	rolesPermissionsTableName = "auth.roles_permissions"
)

// RolesPermission entity
type RolesPermission struct {
	ID           uuid.UUID `json:"id"`
	RoleID       uuid.UUID `json:"role_id"`
	PermissionID uuid.UUID `json:"permission_id"`
	commonEntity.Auditable
}

// TableName define table name of the struct
func (m *RolesPermission) TableName() string {
	return rolesPermissionsTableName
}

// NewRolesPermission constructor
func NewRolesPermission(roleID, permissionID, createdBy uuid.UUID) *RolesPermission {
	return &RolesPermission{
		ID:           uuid.New(),
		RoleID:       roleID,
		PermissionID: permissionID,
		Auditable:    commonEntity.NewAuditable(createdBy),
	}
}
