package repository

import (
	"context"

	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
)

// OrgUnitUpdaterRepositoryUseCase defines the interface for updating org_unit records.
type OrgUnitUpdaterRepositoryUseCase interface {
	// Update modifies an existing org_unit in the database.
	Update(ctx context.Context, e *entity.OrgUnit) error
}

// OrgUnitUpdaterRepository is the GORM implementation of OrgUnitUpdaterRepository.
type OrgUnitUpdaterRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewOrgUnitUpdaterRepository creates a new OrgUnitUpdaterRepository.
func NewOrgUnitUpdaterRepository(db *gorm.DB, cache interfaces.Cacheable) *OrgUnitUpdaterRepository {
	return &OrgUnitUpdaterRepository{
		db:    db,
		cache: cache,
	}
}

// Update modifies an existing org_unit in the database.
func (r *OrgUnitUpdaterRepository) Update(ctx context.Context, e *entity.OrgUnit) error {
	if err := r.db.WithContext(ctx).Save(e).Error; err != nil {
		return errors.Wrap(err, "[OrgUnitUpdaterRepository-Update] failed to update org_unit")
	}
	return nil
}
