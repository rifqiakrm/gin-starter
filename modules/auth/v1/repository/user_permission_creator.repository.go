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

// UserPermissionCreatorRepositoryUseCase defines the interface for creating or updating user_permission records.
type UserPermissionCreatorRepositoryUseCase interface {
	// CreateOrUpdate inserts or revives multiple user_permission records.
	// If a record was soft-deleted, it revives it instead of duplicating.
	CreateOrUpdate(ctx context.Context, userID uuid.UUID, perms []*entity.UserPermission) error
}

// UserPermissionCreatorRepository is the GORM implementation of UserPermissionCreatorRepository.
type UserPermissionCreatorRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewUserPermissionCreatorRepository creates a new UserPermissionCreatorRepository.
func NewUserPermissionCreatorRepository(db *gorm.DB, cache interfaces.Cacheable) *UserPermissionCreatorRepository {
	return &UserPermissionCreatorRepository{
		db:    db,
		cache: cache,
	}
}

// CreateOrUpdate inserts or revives multiple user_permission records for a given user.
// If a record already exists and is soft-deleted, it revives it.
func (r *UserPermissionCreatorRepository) CreateOrUpdate(ctx context.Context, userID uuid.UUID, perms []*entity.UserPermission) error {
	if len(perms) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, perm := range perms {
			var existing entity.UserPermission

			// Find existing (including soft-deleted)
			err := tx.Unscoped().
				Where("user_id = ? AND permission_id = ?", userID, perm.PermissionID).
				First(&existing).Error

			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					// Create new record
					if err := tx.Create(&perm).Error; err != nil {
						return errors.Wrapf(err, "[UserPermissionCreatorRepository-CreateOrUpdate] failed to create user_permission for permission_id=%v", perm.PermissionID)
					}
					continue
				}
				return errors.Wrapf(err, "[UserPermissionCreatorRepository-CreateOrUpdate] failed to query user_permission for permission_id=%v", perm.PermissionID)
			}

			// Found → revive if soft-deleted
			if existing.DeletedAt.Valid {
				existing.DeletedAt.Valid = false
				existing.DeletedAt.Time = time.Time{}
			}

			// Update auditing fields
			existing.UpdatedBy = perm.UpdatedBy
			existing.UpdatedAt = time.Now()

			// Save changes
			if err := tx.Save(&existing).Error; err != nil {
				return errors.Wrapf(err, "[UserPermissionCreatorRepository-CreateOrUpdate] failed to update user_permission for permission_id=%v", perm.PermissionID)
			}
		}

		return nil
	})
}
