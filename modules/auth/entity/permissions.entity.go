package entity

import (
	"database/sql"

	"github.com/google/uuid"

	"gin-starter/common/sqlconv"
	commonEntity "gin-starter/entity"
)

const (
	permissionsTableName = "auth.permissions"
)

// Permission entity
type Permission struct {
	ID          uuid.UUID      `json:"id"`
	Key         string         `json:"key"`
	Description sql.NullString `json:"description"`
	commonEntity.Auditable
}

// TableName define table name of the struct
func (m *Permission) TableName() string {
	return permissionsTableName
}

// NewPermission constructor
func NewPermission(key, description string, createdBy uuid.UUID) *Permission {
	return &Permission{
		ID:          uuid.New(),
		Key:         key,
		Description: sqlconv.StringToNullString(description),
		Auditable:   commonEntity.NewAuditable(createdBy),
	}
}
