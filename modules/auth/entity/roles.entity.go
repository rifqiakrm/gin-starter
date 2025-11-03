package entity

import (
	"database/sql"

	"github.com/google/uuid"

	"gin-starter/common/sqlconv"
	commonEntity "gin-starter/entity"
)

const (
	rolesTableName = "auth.roles"
)

// Role entity
type Role struct {
	ID          uuid.UUID      `json:"id"`
	OrgUnitID   uuid.UUID      `json:"org_unit_id"`
	Name        string         `json:"name"`
	Description sql.NullString `json:"description"`
	Permissions []*Permission  `json:"permissions" gorm:"many2many:auth.roles_permissions;joinForeignKey:RoleID;joinReferences:PermissionID"`
	commonEntity.Auditable
}

// TableName define table name of the struct
func (m *Role) TableName() string {
	return rolesTableName
}

// NewRole constructor
func NewRole(orgUnitID uuid.UUID, name, description string, createdBy uuid.UUID) *Role {
	return &Role{
		ID:          uuid.New(),
		OrgUnitID:   orgUnitID,
		Name:        name,
		Description: sqlconv.StringToNullString(description),
		Auditable:   commonEntity.NewAuditable(createdBy),
	}
}
