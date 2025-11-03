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

// OrganizationFinderRepositoryUseCase defines the interface for retrieving organization records.
type OrganizationFinderRepositoryUseCase interface {
	// FindByID retrieves a organization by its ID.
	// If includeDeleted is true, soft-deleted records will also be considered.
	FindByID(ctx context.Context, id uuid.UUID, includeDeleted bool) (*entity.Organization, error)
	// FindAll retrieves a list of organization records with pagination and meta info.
	FindAll(ctx context.Context, limit, offset int) ([]*entity.Organization, *commonResource.Meta, error)
	// FindByName retrieves a organization by its unique field
	FindByName(ctx context.Context, name string, includeDeleted bool) (*entity.Organization, error)
}

// OrganizationFinderRepository is the GORM implementation of OrganizationFinderRepositoryUseCase.
type OrganizationFinderRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewOrganizationFinderRepository creates a new OrganizationFinderRepository.
func NewOrganizationFinderRepository(db *gorm.DB, cache interfaces.Cacheable) *OrganizationFinderRepository {
	return &OrganizationFinderRepository{
		db:    db,
		cache: cache,
	}
}

// FindByID retrieves a organization by its ID.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *OrganizationFinderRepository) FindByID(ctx context.Context, id uuid.UUID, includeDeleted bool) (*entity.Organization, error) {
	var e entity.Organization

	query := r.db.WithContext(ctx)
	if includeDeleted {
		query = query.Unscoped()
	}

	if err := query.First(&e, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "[OrganizationFinderRepository-FindByID] failed to find organization")
	}

	return &e, nil
}

// FindAll retrieves a list of organization records with pagination and meta info.
func (r *OrganizationFinderRepository) FindAll(ctx context.Context, limit, offset int) ([]*entity.Organization, *commonResource.Meta, error) {
	var (
		list  []*entity.Organization
		total int64
	)

	// count total records
	if err := r.db.WithContext(ctx).Model(&entity.Organization{}).Count(&total).Error; err != nil {
		return nil, nil, errors.Wrap(err, "[OrganizationFinderRepository-FindAll] failed to count organization records")
	}

	query := r.db.WithContext(ctx).Model(&entity.Organization{})

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&list).Error; err != nil {
		return nil, nil, errors.Wrap(err, "[OrganizationFinderRepository-FindAll] failed to find list of organization")
	}

	// build meta
	meta := commonResource.BuildMeta(total, limit, offset)

	return list, meta, nil
}

// FindByName retrieves a organization by its name.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *OrganizationFinderRepository) FindByName(ctx context.Context, name string, includeDeleted bool) (*entity.Organization, error) {
	var e entity.Organization

	query := r.db.WithContext(ctx)
	if includeDeleted {
		query = query.Unscoped()
	}

	if err := query.First(&e, "name = ?", name).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "[OrganizationFinderRepository-FindByName] failed to find organization")
	}

	return &e, nil
}
