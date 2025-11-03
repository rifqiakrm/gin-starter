package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
)

// RoleDeleterRepositoryUseCase defines the interface for soft-deleting role records.
type RoleDeleterRepositoryUseCase interface {
	// Delete performs a soft-delete by updating deleted_by and deleted_at fields.
	Delete(ctx context.Context, id, deletedBy uuid.UUID) error
}

// RoleDeleterRepository is the GORM implementation of RoleDeleterRepository.
type RoleDeleterRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewRoleDeleterRepository creates a new RoleDeleterRepository.
func NewRoleDeleterRepository(db *gorm.DB, cache interfaces.Cacheable) *RoleDeleterRepository {
	return &RoleDeleterRepository{
		db:    db,
		cache: cache,
	}
}

// Delete soft-deletes a role and its associated role_permissions atomically.
func (r *RoleDeleterRepository) Delete(ctx context.Context, id, deletedBy uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()

		// Soft delete role_permissions first
		if err := tx.Model(&entity.RolesPermission{}).
			Where("role_id = ? AND deleted_at IS NULL", id).
			Updates(map[string]interface{}{
				"deleted_at": now,
				"deleted_by": deletedBy,
			}).Error; err != nil {
			return errors.Wrap(err, "[RoleDeleterRepository-Delete] failed to soft delete role_permissions")
		}

		// Soft delete the role itself
		if err := tx.Model(&entity.Role{}).
			Where("id = ? AND deleted_at IS NULL", id).
			Updates(map[string]interface{}{
				"deleted_at": now,
				"deleted_by": deletedBy,
			}).Error; err != nil {
			return errors.Wrap(err, "[RoleDeleterRepository-Delete] failed to soft delete role")
		}

		return nil
	})
}
