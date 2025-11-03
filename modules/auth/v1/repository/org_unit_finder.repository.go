package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
	commonResource "gin-starter/resource"
)

// OrgUnitFinderRepositoryUseCase defines the interface for retrieving org_unit records.
type OrgUnitFinderRepositoryUseCase interface {
	// FindByID retrieves a org_unit by its ID.
	// If includeDeleted is true, soft-deleted records will also be considered.
	FindByID(ctx context.Context, id uuid.UUID, includeDeleted bool) (*entity.OrgUnit, error)
	// FindAll retrieves a list of org_unit records with pagination and meta info.
	FindAll(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]*entity.OrgUnit, *commonResource.Meta, error)
	// FindByName retrieves a org_unit by its unique field
	FindByName(ctx context.Context, orgID uuid.UUID, name string, includeDeleted bool) (*entity.OrgUnit, error)
}

// OrgUnitFinderRepository is the GORM implementation of OrgUnitFinderRepositoryUseCase.
type OrgUnitFinderRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewOrgUnitFinderRepository creates a new OrgUnitFinderRepository.
func NewOrgUnitFinderRepository(db *gorm.DB, cache interfaces.Cacheable) *OrgUnitFinderRepository {
	return &OrgUnitFinderRepository{
		db:    db,
		cache: cache,
	}
}

// FindByID retrieves a org_unit by its ID.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *OrgUnitFinderRepository) FindByID(ctx context.Context, id uuid.UUID, includeDeleted bool) (*entity.OrgUnit, error) {
	var e entity.OrgUnit

	query := r.db.WithContext(ctx)
	if includeDeleted {
		query = query.Unscoped()
	}

	if err := query.First(&e, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "[OrgUnitFinderRepository-FindByID] failed to find org_unit")
	}

	return &e, nil
}

// FindAll retrieves a list of org_unit records with pagination and meta info.
func (r *OrgUnitFinderRepository) FindAll(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]*entity.OrgUnit, *commonResource.Meta, error) {
	var (
		list  []*entity.OrgUnit
		total int64
	)

	// count total records
	if err := r.db.WithContext(ctx).Model(&entity.OrgUnit{}).Where("org_id = ?", orgID).Count(&total).Error; err != nil {
		return nil, nil, errors.Wrap(err, "[OrgUnitFinderRepository-FindAll] failed to count org_unit records")
	}

	query := r.db.WithContext(ctx).Where("org_id = ?", orgID).Model(&entity.OrgUnit{})

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&list).Error; err != nil {
		return nil, nil, errors.Wrap(err, "[OrgUnitFinderRepository-FindAll] failed to find list of org_unit")
	}

	// build meta
	meta := commonResource.BuildMeta(total, limit, offset)

	return list, meta, nil
}

// FindByName retrieves an org_unit by its name.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *OrgUnitFinderRepository) FindByName(ctx context.Context, orgID uuid.UUID, name string, includeDeleted bool) (*entity.OrgUnit, error) {
	var e entity.OrgUnit

	query := r.db.WithContext(ctx)
	if includeDeleted {
		query = query.Unscoped()
	}

	if err := query.First(&e, "name = ? AND org_id = ?", name, orgID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "[OrgUnitFinderRepository-FindByName] failed to find org_unit")
	}

	return &e, nil
}
