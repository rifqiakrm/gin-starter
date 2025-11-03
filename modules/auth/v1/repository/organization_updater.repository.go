package repository

import (
	"context"

	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
)

// OrganizationUpdaterRepositoryUseCase defines the interface for updating organization records.
type OrganizationUpdaterRepositoryUseCase interface {
	// Update modifies an existing organization in the database.
	Update(ctx context.Context, e *entity.Organization) error
}

// OrganizationUpdaterRepository is the GORM implementation of OrganizationUpdaterRepository.
type OrganizationUpdaterRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewOrganizationUpdaterRepository creates a new OrganizationUpdaterRepository.
func NewOrganizationUpdaterRepository(db *gorm.DB, cache interfaces.Cacheable) *OrganizationUpdaterRepository {
	return &OrganizationUpdaterRepository{
		db:    db,
		cache: cache,
	}
}

// Update modifies an existing organization in the database.
func (r *OrganizationUpdaterRepository) Update(ctx context.Context, e *entity.Organization) error {
	if err := r.db.WithContext(ctx).Save(e).Error; err != nil {
		return errors.Wrap(err, "[OrganizationUpdaterRepository-Update] failed to update organization")
	}
	return nil
}
