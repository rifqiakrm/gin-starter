package entity

import (
	"github.com/google/uuid"

	commonEntity "gin-starter/entity"
)

const (
	userPermissionsTableName = "auth.user_permissions"
)

// UserPermission entity
type UserPermission struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	PermissionID uuid.UUID `json:"permission_id"`
	commonEntity.Auditable
}

// TableName define table name of the struct
func (m *UserPermission) TableName() string {
	return userPermissionsTableName
}

// NewUserPermission constructor
func NewUserPermission(userID, permissionID uuid.UUID, createdBy uuid.UUID) *UserPermission {
	return &UserPermission{
		ID:           uuid.New(),
		UserID:       userID,
		PermissionID: permissionID,
		Auditable:    commonEntity.NewAuditable(createdBy),
	}
}
