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

// RolesPermissionDeleterRepositoryUseCase defines the interface for soft-deleting roles_permission records.
type RolesPermissionDeleterRepositoryUseCase interface {
	// Delete performs a soft-delete by updating deleted_by and deleted_at fields.
	Delete(ctx context.Context, id, deletedBy uuid.UUID) error
}

// RolesPermissionDeleterRepository is the GORM implementation of RolesPermissionDeleterRepository.
type RolesPermissionDeleterRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewRolesPermissionDeleterRepository creates a new RolesPermissionDeleterRepository.
func NewRolesPermissionDeleterRepository(db *gorm.DB, cache interfaces.Cacheable) *RolesPermissionDeleterRepository {
	return &RolesPermissionDeleterRepository{
		db:    db,
		cache: cache,
	}
}

// Delete performs a soft-delete by updating deleted_by and deleted_at fields.
func (r *RolesPermissionDeleterRepository) Delete(ctx context.Context, id, deletedBy uuid.UUID) error {
	if err := r.db.WithContext(ctx).
		Model(&entity.RolesPermission{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"deleted_by": deletedBy,
			"updated_at": time.Now(),
			"deleted_at": time.Now(),
		}).Error; err != nil {
		return errors.Wrap(err, "[RolesPermissionDeleterRepository-Delete] failed to delete roles_permission")
	}
	return nil
}
