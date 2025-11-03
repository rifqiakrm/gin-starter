package repository

import (
	"context"
	"time"

	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
)

// RolesPermissionCreatorRepositoryUseCase defines the interface for creating or updating roles_permission records.
type RolesPermissionCreatorRepositoryUseCase interface {
	// CreateOrUpdate inserts a new roles_permission into the database, or updates it if it already exists.
	CreateOrUpdate(ctx context.Context, e *entity.RolesPermission) error
}

// RolesPermissionCreatorRepository is the GORM implementation of RolesPermissionCreatorRepository.
type RolesPermissionCreatorRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewRolesPermissionCreatorRepository creates a new RolesPermissionCreatorRepository.
func NewRolesPermissionCreatorRepository(db *gorm.DB, cache interfaces.Cacheable) *RolesPermissionCreatorRepository {
	return &RolesPermissionCreatorRepository{
		db:    db,
		cache: cache,
	}
}

// CreateOrUpdate inserts a new roles_permission or updates it if it already exists.
// If the record was soft-deleted, it revives it instead of duplicating.
func (r *RolesPermissionCreatorRepository) CreateOrUpdate(ctx context.Context, e *entity.RolesPermission) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing entity.RolesPermission

		// Customize the unique key fields below to match your entity
		err := tx.Unscoped().
			Where("id = ?", e.ID).
			First(&existing).Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Not found → create new
				if err := tx.Create(e).Error; err != nil {
					return errors.Wrap(err, "[RolesPermissionCreatorRepository-CreateOrUpdate] failed to create roles_permission")
				}
				return nil
			}
			// Other DB errors
			return errors.Wrap(err, "[RolesPermissionCreatorRepository-CreateOrUpdate] failed to query roles_permission")
		}

		// Found → check if soft-deleted
		if existing.DeletedAt.Valid {
			existing.DeletedAt.Valid = false
			existing.DeletedAt.Time = time.Time{}
		}

		// Update auditable fields (if applicable)
		existing.UpdatedBy = e.UpdatedBy
		existing.UpdatedAt = e.UpdatedAt

		// Copy other updatable fields (optional customization point)
		// e.g., existing.Name = e.Name, existing.Description = e.Description

		if err := tx.Save(&existing).Error; err != nil {
			return errors.Wrap(err, "[RolesPermissionCreatorRepository-CreateOrUpdate] failed to update roles_permission")
		}

		return nil
	})
}
