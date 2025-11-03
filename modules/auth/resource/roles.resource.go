package resource

import (
	"gin-starter/common/constant"
	"gin-starter/modules/auth/entity"
	commonResource "gin-starter/resource"
)

// RoleResource is the API resource for Role
type RoleResource struct {
	ID          string                `json:"id"`
	Name        string                `json:"name"`
	Description string                `json:"description"`
	Perms       []*PermissionResource `json:"perms,omitempty"`
	CreatedAt   string                `json:"created_at"`
	UpdatedAt   string                `json:"updated_at"`
}

// CreateRoleRequest is the payload to create Role
type CreateRoleRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description" binding:"required"`
	Perms       []string `json:"perms"`
}

// UpdateRoleRequest is the payload to update Role
type UpdateRoleRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Perms       []string `json:"perms"`
}

// NewRoleResource maps entity.Role -> resource.RoleResource
func NewRoleResource(e *entity.Role) *RoleResource {
	if e == nil {
		return nil
	}
	return &RoleResource{
		ID:          e.ID.String(),
		Name:        e.Name,
		Description: e.Description.String,
		Perms:       commonResource.NewResourceList(e.Permissions, NewPermissionResource),
		CreatedAt:   e.CreatedAt.Format(constant.DefaultTimeFormat),
		UpdatedAt:   e.UpdatedAt.Format(constant.DefaultTimeFormat),
	}
}
