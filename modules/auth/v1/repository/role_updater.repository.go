package repository

import (
	"context"

	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
)

// RoleUpdaterRepositoryUseCase defines the interface for updating role records.
type RoleUpdaterRepositoryUseCase interface {
	// Update modifies an existing role in the database.
	Update(ctx context.Context, e *entity.Role) error
}

// RoleUpdaterRepository is the GORM implementation of RoleUpdaterRepository.
type RoleUpdaterRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewRoleUpdaterRepository creates a new RoleUpdaterRepository.
func NewRoleUpdaterRepository(db *gorm.DB, cache interfaces.Cacheable) *RoleUpdaterRepository {
	return &RoleUpdaterRepository{
		db:    db,
		cache: cache,
	}
}

// Update modifies an existing role in the database.
func (r *RoleUpdaterRepository) Update(ctx context.Context, e *entity.Role) error {
	if err := r.db.WithContext(ctx).Save(e).Error; err != nil {
		return errors.Wrap(err, "[RoleUpdaterRepository-Update] failed to update role")
	}
	return nil
}
