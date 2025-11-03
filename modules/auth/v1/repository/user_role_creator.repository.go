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

// UserRoleCreatorRepositoryUseCase defines the interface for creating user_role records.
type UserRoleCreatorRepositoryUseCase interface {
	// CreateOrUpdate inserts or revives multiple user_role records.
	// If a record was soft-deleted, it revives it instead of duplicating.
	CreateOrUpdate(ctx context.Context, userID uuid.UUID, roles []*entity.UserRole) error
}

// UserRoleCreatorRepository is the GORM implementation of UserRoleCreatorRepository.
type UserRoleCreatorRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewUserRoleCreatorRepository creates a new UserRoleCreatorRepository.
func NewUserRoleCreatorRepository(db *gorm.DB, cache interfaces.Cacheable) *UserRoleCreatorRepository {
	return &UserRoleCreatorRepository{
		db:    db,
		cache: cache,
	}
}

// CreateOrUpdate inserts or revives multiple user_role records.
// If a record already exists and is soft-deleted, it revives it.
func (r *UserRoleCreatorRepository) CreateOrUpdate(ctx context.Context, userID uuid.UUID, roles []*entity.UserRole) error {
	if len(roles) == 0 {
		return nil
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, role := range roles {
			var existing entity.UserRole

			// Find existing (including soft-deleted)
			err := tx.Unscoped().
				Where("user_id = ? AND role_id = ?", userID, role.RoleID).
				First(&existing).Error

			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					// Create new record
					if err := tx.Create(&role).Error; err != nil {
						return errors.Wrapf(err, "[UserRoleCreatorRepository-CreateOrUpdate] failed to create user_role for role_id=%v", role.RoleID)
					}
					continue
				}
				return errors.Wrapf(err, "[UserRoleCreatorRepository-CreateOrUpdate] failed to query user_role for role_id=%v", role.RoleID)
			}

			// Found existing → revive if soft-deleted
			if existing.DeletedAt.Valid {
				existing.DeletedAt.Valid = false
				existing.DeletedAt.Time = time.Time{} // reset
			}

			// Update auditing fields
			existing.UpdatedAt = time.Now()
			existing.UpdatedBy = role.UpdatedBy

			// Save changes
			if err := tx.Save(&existing).Error; err != nil {
				return errors.Wrapf(err, "[UserRoleCreatorRepository-CreateOrUpdate] failed to update user_role for role_id=%v", role.RoleID)
			}
		}

		return nil
	})
}
