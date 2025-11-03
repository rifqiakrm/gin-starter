package repository

import (
	"context"

	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
)

// OrganizationCreatorRepositoryUseCase defines the interface for creating organization records.
type OrganizationCreatorRepositoryUseCase interface {
	// Create inserts a new organization into the database.
	Create(ctx context.Context, e *entity.Organization) error
}

// OrganizationCreatorRepository is the GORM implementation of OrganizationCreatorRepository.
type OrganizationCreatorRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewOrganizationCreatorRepository creates a new OrganizationCreatorRepository.
func NewOrganizationCreatorRepository(db *gorm.DB, cache interfaces.Cacheable) *OrganizationCreatorRepository {
	return &OrganizationCreatorRepository{
		db:    db,
		cache: cache,
	}
}

// Create inserts a new organization into the database.
func (r *OrganizationCreatorRepository) Create(ctx context.Context, e *entity.Organization) error {
	if err := r.db.WithContext(ctx).Create(e).Error; err != nil {
		return errors.Wrap(err, "[OrganizationCreatorRepository-Create] failed to create organization")
	}
	return nil
}
