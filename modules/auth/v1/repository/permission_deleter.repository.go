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

// PermissionDeleterRepositoryUseCase defines the interface for soft-deleting permission records.
type PermissionDeleterRepositoryUseCase interface {
	// Delete performs a soft-delete by updating deleted_by and deleted_at fields.
	Delete(ctx context.Context, id, deletedBy uuid.UUID) error
}

// PermissionDeleterRepository is the GORM implementation of PermissionDeleterRepository.
type PermissionDeleterRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewPermissionDeleterRepository creates a new PermissionDeleterRepository.
func NewPermissionDeleterRepository(db *gorm.DB, cache interfaces.Cacheable) *PermissionDeleterRepository {
	return &PermissionDeleterRepository{
		db:    db,
		cache: cache,
	}
}

// Delete performs a soft-delete by updating deleted_by and deleted_at fields.
func (r *PermissionDeleterRepository) Delete(ctx context.Context, id, deletedBy uuid.UUID) error {
	if err := r.db.WithContext(ctx).
		Model(&entity.Permission{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"deleted_by": deletedBy,
			"updated_at": time.Now(),
			"deleted_at": time.Now(),
		}).Error; err != nil {
		return errors.Wrap(err, "[PermissionDeleterRepository-Delete] failed to delete permission")
	}
	return nil
}
