package entity

import (
	"github.com/google/uuid"

	commonEntity "gin-starter/entity"
)

const (
	userRolesTableName = "auth.user_roles"
)

// UserRole entity
type UserRole struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
	RoleID uuid.UUID `json:"role_id"`
	commonEntity.Auditable
}

// TableName define table name of the struct
func (m *UserRole) TableName() string {
	return userRolesTableName
}

// NewUserRole constructor
func NewUserRole(userID, roleID uuid.UUID, createdBy uuid.UUID) *UserRole {
	return &UserRole{
		ID:        uuid.New(),
		UserID:    userID,
		RoleID:    roleID,
		Auditable: commonEntity.NewAuditable(createdBy),
	}
}
