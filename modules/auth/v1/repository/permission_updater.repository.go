package repository

import (
	"context"

	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/interfaces"
)

// PermissionUpdaterRepositoryUseCase defines the interface for updating permission records.
type PermissionUpdaterRepositoryUseCase interface {
	// Update modifies an existing permission in the database.
	Update(ctx context.Context, e interface{}) error
}

// PermissionUpdaterRepository is the GORM implementation of PermissionUpdaterRepository.
type PermissionUpdaterRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewPermissionUpdaterRepository creates a new PermissionUpdaterRepository.
func NewPermissionUpdaterRepository(db *gorm.DB, cache interfaces.Cacheable) *PermissionUpdaterRepository {
	return &PermissionUpdaterRepository{
		db:    db,
		cache: cache,
	}
}

// Update modifies an existing permission in the database.
func (r *PermissionUpdaterRepository) Update(ctx context.Context, e interface{}) error {
	if err := r.db.WithContext(ctx).Save(e).Error; err != nil {
		return errors.Wrap(err, "[PermissionUpdaterRepository-Update] failed to update permission")
	}
	return nil
}
