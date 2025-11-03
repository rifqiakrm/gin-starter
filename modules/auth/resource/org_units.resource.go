package resource

import (
	"gin-starter/common/constant"
	"gin-starter/modules/auth/entity"
)

// OrgUnitResource is the API resource for OrgUnit
type OrgUnitResource struct {
	ID        string `json:"id"`
	OrgID     string `json:"org_id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// CreateOrgUnitRequest is the payload to create OrgUnit
type CreateOrgUnitRequest struct {
	Name string `json:"name" binding:"required"`
}

// UpdateOrgUnitRequest is the payload to update OrgUnit
type UpdateOrgUnitRequest struct {
	Name string `json:"name"`
}

// NewOrgUnitResource maps entity.OrgUnit -> resource.OrgUnitResource
func NewOrgUnitResource(e *entity.OrgUnit) *OrgUnitResource {
	if e == nil {
		return nil
	}
	return &OrgUnitResource{
		ID:        e.ID.String(),
		OrgID:     e.OrgID.String(),
		Name:      e.Name,
		CreatedAt: e.CreatedAt.Format(constant.DefaultTimeFormat),
		UpdatedAt: e.UpdatedAt.Format(constant.DefaultTimeFormat),
	}
}
