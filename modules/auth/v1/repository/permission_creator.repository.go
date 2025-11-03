package repository

import (
	"context"

	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
)

// PermissionCreatorRepositoryUseCase defines the interface for creating permission records.
type PermissionCreatorRepositoryUseCase interface {
	// Create inserts a new permission into the database.
	Create(ctx context.Context, e []*entity.Permission) error
}

// PermissionCreatorRepository is the GORM implementation of PermissionCreatorRepository.
type PermissionCreatorRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewPermissionCreatorRepository creates a new PermissionCreatorRepository.
func NewPermissionCreatorRepository(db *gorm.DB, cache interfaces.Cacheable) *PermissionCreatorRepository {
	return &PermissionCreatorRepository{
		db:    db,
		cache: cache,
	}
}

// Create inserts a new permission into the database.
func (r *PermissionCreatorRepository) Create(ctx context.Context, e []*entity.Permission) error {
	if err := r.db.WithContext(ctx).Create(e).Error; err != nil {
		return errors.Wrap(err, "[PermissionCreatorRepository-Create] failed to create permission")
	}
	return nil
}
