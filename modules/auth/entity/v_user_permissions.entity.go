package entity

import (
	"github.com/google/uuid"
)

const (
	vUserPermissionsTableName = "auth.v_user_permissions"
)

// VUserPermission entity
type VUserPermission struct {
	UserID        uuid.UUID `json:"user_id"`
	PermissionKey string    `json:"permission_key"`
}

// TableName define table name of the struct
func (m *VUserPermission) TableName() string {
	return vUserPermissionsTableName
}
