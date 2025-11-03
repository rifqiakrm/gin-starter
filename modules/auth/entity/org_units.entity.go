package entity

import (
	"github.com/google/uuid"

	commonEntity "gin-starter/entity"
)

const (
	orgUnitsTableName = "auth.org_units"
)

// OrgUnit entity
type OrgUnit struct {
	ID    uuid.UUID `json:"id"`
	OrgID uuid.UUID `json:"org_id"`
	Name  string    `json:"name"`
	commonEntity.Auditable
}

// TableName define table name of the struct
func (m *OrgUnit) TableName() string {
	return orgUnitsTableName
}

// NewOrgUnit constructor
func NewOrgUnit(orgID uuid.UUID, name string, createdBy uuid.UUID) *OrgUnit {
	return &OrgUnit{
		ID:        uuid.New(),
		OrgID:     orgID,
		Name:      name,
		Auditable: commonEntity.NewAuditable(createdBy),
	}
}
