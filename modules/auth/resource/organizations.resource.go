package resource

import (
	"gin-starter/common/constant"
	"gin-starter/modules/auth/entity"
)

// OrganizationResource is the API resource for Organization
type OrganizationResource struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// CreateOrganizationRequest is the payload to create Organization
type CreateOrganizationRequest struct {
	Name string `json:"name" binding:"required"`
}

// UpdateOrganizationRequest is the payload to update Organization
type UpdateOrganizationRequest struct {
	Name string `json:"name"`
}

// NewOrganizationResource maps entity.Organization -> resource.OrganizationResource
func NewOrganizationResource(e *entity.Organization) *OrganizationResource {
	if e == nil {
		return nil
	}
	return &OrganizationResource{
		ID:        e.ID.String(),
		Name:      e.Name,
		CreatedAt: e.CreatedAt.Format(constant.DefaultTimeFormat),
		UpdatedAt: e.UpdatedAt.Format(constant.DefaultTimeFormat),
	}
}
