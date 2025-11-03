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

// RoleFinderRepositoryUseCase defines the interface for retrieving role records.
type RoleFinderRepositoryUseCase interface {
	// FindByID retrieves a role by its ID.
	// If includeDeleted is true, soft-deleted records will also be considered.
	FindByID(ctx context.Context, orgUnitID uuid.UUID, id uuid.UUID, includeDeleted bool) (*entity.Role, error)
	// FindAll retrieves a list of role records with pagination and meta info.
	FindAll(ctx context.Context, orgUnitID uuid.UUID, limit, offset int) ([]*entity.Role, *commonResource.Meta, error)
	// FindByName retrieves a role by its unique field
	FindByName(ctx context.Context, orgUnitID uuid.UUID, name string, includeDeleted bool) (*entity.Role, error)
}

// RoleFinderRepository is the GORM implementation of RoleFinderRepositoryUseCase.
type RoleFinderRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewRoleFinderRepository creates a new RoleFinderRepository.
func NewRoleFinderRepository(db *gorm.DB, cache interfaces.Cacheable) *RoleFinderRepository {
	return &RoleFinderRepository{
		db:    db,
		cache: cache,
	}
}

// FindByID retrieves a role by its ID.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *RoleFinderRepository) FindByID(ctx context.Context, orgUnitID uuid.UUID, id uuid.UUID, includeDeleted bool) (*entity.Role, error) {
	var e entity.Role

	query := r.db.WithContext(ctx).Preload("Permissions", func(db *gorm.DB) *gorm.DB {
		return db.
			Joins("JOIN auth.roles_permissions rp ON rp.permission_id = permissions.id").
			Where("rp.deleted_at IS NULL")
	})
	if includeDeleted {
		query = query.Unscoped()
	}

	if err := query.First(&e, "id = ? AND org_unit_id = ?", id, orgUnitID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "[RoleFinderRepository-FindByID] failed to find role")
	}

	return &e, nil
}

// FindAll retrieves a list of role records with pagination and meta info.
func (r *RoleFinderRepository) FindAll(ctx context.Context, orgUnitID uuid.UUID, limit, offset int) ([]*entity.Role, *commonResource.Meta, error) {
	var (
		list  []*entity.Role
		total int64
	)

	// count total records
	if err := r.db.WithContext(ctx).Model(&entity.Role{}).Where("org_unit_id = ?", orgUnitID).Count(&total).Error; err != nil {
		return nil, nil, errors.Wrap(err, "[RoleFinderRepository-FindAll] failed to count role records")
	}

	query := r.db.WithContext(ctx).Model(&entity.Role{})

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&list).Error; err != nil {
		return nil, nil, errors.Wrap(err, "[RoleFinderRepository-FindAll] failed to find list of role")
	}

	// build meta
	meta := commonResource.BuildMeta(total, limit, offset)

	return list, meta, nil
}

// FindByName retrieves a role by its name.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *RoleFinderRepository) FindByName(ctx context.Context, orgUnitID uuid.UUID, name string, includeDeleted bool) (*entity.Role, error) {
	var e entity.Role

	query := r.db.WithContext(ctx).Preload("Permissions", func(db *gorm.DB) *gorm.DB {
		return db.
			Joins("JOIN auth.roles_permissions rp ON rp.permission_id = permissions.id").
			Where("rp.deleted_at IS NULL")
	})
	if includeDeleted {
		query = query.Unscoped()
	}

	if err := query.First(&e, "name = ? AND org_unit_id = ?", name, orgUnitID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "[RoleFinderRepository-FindByName] failed to find role")
	}

	return &e, nil
}
