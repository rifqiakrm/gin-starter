package repository

import (
	"context"

	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
)

// OrgUnitCreatorRepositoryUseCase defines the interface for creating org_unit records.
type OrgUnitCreatorRepositoryUseCase interface {
	// Create inserts a new org_unit into the database.
	Create(ctx context.Context, e *entity.OrgUnit) error
}

// OrgUnitCreatorRepository is the GORM implementation of OrgUnitCreatorRepository.
type OrgUnitCreatorRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewOrgUnitCreatorRepository creates a new OrgUnitCreatorRepository.
func NewOrgUnitCreatorRepository(db *gorm.DB, cache interfaces.Cacheable) *OrgUnitCreatorRepository {
	return &OrgUnitCreatorRepository{
		db:    db,
		cache: cache,
	}
}

// Create inserts a new org_unit into the database.
func (r *OrgUnitCreatorRepository) Create(ctx context.Context, e *entity.OrgUnit) error {
	if err := r.db.WithContext(ctx).Create(e).Error; err != nil {
		return errors.Wrap(err, "[OrgUnitCreatorRepository-Create] failed to create org_unit")
	}
	return nil
}
