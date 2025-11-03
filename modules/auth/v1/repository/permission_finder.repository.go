package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"gorm.io/gorm"

	commonCache "gin-starter/common/cache"
	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
	commonResource "gin-starter/resource"
)

// PermissionFinderRepositoryUseCase defines the interface for retrieving permission records.
type PermissionFinderRepositoryUseCase interface {
	// FindByID retrieves a permission by its ID.
	// If includeDeleted is true, soft-deleted records will also be considered.
	FindByID(ctx context.Context, id uuid.UUID, includeDeleted bool) (*entity.Permission, error)
	// FindByIDs retrieves permissions by their IDs.
	// If includeDeleted is true, it will also search among soft-deleted records.
	FindByIDs(ctx context.Context, ids []uuid.UUID, includeDeleted bool) ([]*entity.Permission, error)
	// FindAllPermissionsByUserID retrieves permission from v_user_permissions
	FindAllPermissionsByUserID(ctx context.Context, userID uuid.UUID) ([]string, error)
	// FindAll retrieves a list of permission records with pagination and meta info.
	FindAll(ctx context.Context, limit, offset int) ([]*entity.Permission, *commonResource.Meta, error)
	// FindByKeys retrieves a permission by its keys
	FindByKeys(ctx context.Context, key []string, includeDeleted bool) ([]*entity.Permission, error)
}

// PermissionFinderRepository is the GORM implementation of PermissionFinderRepositoryUseCase.
type PermissionFinderRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewPermissionFinderRepository creates a new PermissionFinderRepository.
func NewPermissionFinderRepository(db *gorm.DB, cache interfaces.Cacheable) *PermissionFinderRepository {
	return &PermissionFinderRepository{
		db:    db,
		cache: cache,
	}
}

// FindByID retrieves a permission by its ID.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *PermissionFinderRepository) FindByID(ctx context.Context, id uuid.UUID, includeDeleted bool) (*entity.Permission, error) {
	var e entity.Permission

	query := r.db.WithContext(ctx)
	if includeDeleted {
		query = query.Unscoped()
	}

	if err := query.First(&e, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "[PermissionFinderRepository-FindByID] failed to find permission")
	}

	return &e, nil
}

// FindByIDs retrieves permissions by their IDs.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *PermissionFinderRepository) FindByIDs(ctx context.Context, ids []uuid.UUID, includeDeleted bool) ([]*entity.Permission, error) {
	if len(ids) == 0 {
		return []*entity.Permission{}, nil
	}

	var permissions []*entity.Permission
	query := r.db.WithContext(ctx)
	if includeDeleted {
		query = query.Unscoped()
	}

	if err := query.Where("id IN ?", ids).Find(&permissions).Error; err != nil {
		return nil, errors.Wrap(err, "[PermissionFinderRepository-FindByIDs] failed to find permissions")
	}

	return permissions, nil
}

// FindAllPermissionsByUserID retrieves all permissions for a given user
// from the auth.v_user_permissions view.
func (r *PermissionFinderRepository) FindAllPermissionsByUserID(ctx context.Context, userID uuid.UUID) ([]string, error) {
	var perms []*entity.VUserPermission
	permsKey := make([]string, 0)

	// find cache
	res, _ := r.cache.Get(fmt.Sprintf(commonCache.UserPermissionsByUserID, userID))

	if res != nil {
		if err := json.Unmarshal(res, &permsKey); err != nil {
			return nil, errors.Wrap(err, "[UserFinderRepository-FindByEmail] failed to unmarshal user")
		}

		return permsKey, nil
	}

	if err := r.db.WithContext(ctx).
		Table((&entity.VUserPermission{}).TableName()).
		Where("user_id = ?", userID).
		Find(&perms).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return permsKey, nil
		}
		return nil, errors.Wrap(err, "[PermissionFinderRepository-FindAllPermissionsByUserID] failed to find user permissions")
	}

	for _, perm := range perms {
		permsKey = append(permsKey, perm.PermissionKey)
	}

	_ = r.cache.Set(fmt.Sprintf(commonCache.UserPermissionsByUserID, userID), permsKey, commonCache.OneHour)

	return permsKey, nil
}

// FindAll retrieves a list of permission records with pagination and meta info.
func (r *PermissionFinderRepository) FindAll(ctx context.Context, limit, offset int) ([]*entity.Permission, *commonResource.Meta, error) {
	var (
		list  []*entity.Permission
		total int64
	)

	// count total records
	if err := r.db.WithContext(ctx).Model(&entity.Permission{}).Count(&total).Error; err != nil {
		return nil, nil, errors.Wrap(err, "[PermissionFinderRepository-FindAll] failed to count permission records")
	}

	query := r.db.WithContext(ctx).Model(&entity.Permission{})

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&list).Error; err != nil {
		return nil, nil, errors.Wrap(err, "[PermissionFinderRepository-FindAll] failed to find list of permission")
	}

	// build meta
	meta := commonResource.BuildMeta(total, limit, offset)

	return list, meta, nil
}

// FindByKeys retrieves a permission by its key.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *PermissionFinderRepository) FindByKeys(ctx context.Context, key []string, includeDeleted bool) ([]*entity.Permission, error) {
	e := make([]*entity.Permission, 0)

	query := r.db.WithContext(ctx)
	if includeDeleted {
		query = query.Unscoped()
	}

	if err := query.First(&e, "key IN ?", key).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "[PermissionFinderRepository-FindByKey] failed to find permission")
	}

	return e, nil
}
