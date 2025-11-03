package entity

import (
	"github.com/google/uuid"

	commonEntity "gin-starter/entity"
)

const (
	organizationsTableName = "auth.organizations"
)

// Organization entity
type Organization struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	commonEntity.Auditable
}

// TableName define table name of the struct
func (m *Organization) TableName() string {
	return organizationsTableName
}

// NewOrganization constructor
func NewOrganization(name string, createdBy uuid.UUID) *Organization {
	return &Organization{
		ID:        uuid.New(),
		Name:      name,
		Auditable: commonEntity.NewAuditable(createdBy),
	}
}
