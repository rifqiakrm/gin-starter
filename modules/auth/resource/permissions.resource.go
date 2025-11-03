package resource

import (
	"gin-starter/common/constant"
	"gin-starter/modules/auth/entity"
)

// PermissionResource is the API resource for Permission
type PermissionResource struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// Permission is a struct of permission request
type Permission struct {
	Key         string `json:"key" binding:"required"`
	Description string `json:"description" binding:"required"`
}

// CreatePermissionRequest is the payload to create Permission
type CreatePermissionRequest struct {
	Perms []Permission `json:"perms" binding:"required"`
}

// UpdatePermissionRequest is the payload to update Permission
type UpdatePermissionRequest struct {
	Key         string `json:"key"`
	Description string `json:"description"`
}

// NewPermissionResource maps entity.Permission -> resource.PermissionResource
func NewPermissionResource(e *entity.Permission) *PermissionResource {
	if e == nil {
		return nil
	}
	return &PermissionResource{
		ID:          e.ID.String(),
		Key:         e.Key,
		Description: e.Description.String,
		CreatedAt:   e.CreatedAt.Format(constant.DefaultTimeFormat),
		UpdatedAt:   e.UpdatedAt.Format(constant.DefaultTimeFormat),
	}
}
