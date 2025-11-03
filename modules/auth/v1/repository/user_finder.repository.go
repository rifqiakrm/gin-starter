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

// UserFinderRepositoryUseCase defines the interface for retrieving user records.
type UserFinderRepositoryUseCase interface {
	// FindByID retrieves a user by its ID.
	// If includeDeleted is true, soft-deleted records will also be considered.
	FindByID(ctx context.Context, orgUnitID uuid.UUID, id uuid.UUID, includeDeleted bool) (*entity.User, error)
	// FindAll retrieves a list of user records with pagination and meta info.
	FindAll(ctx context.Context, orgUnitID uuid.UUID, limit, offset int) ([]*entity.User, *commonResource.Meta, error)
	// FindByEmail retrieves a user by its unique field
	FindByEmail(ctx context.Context, orgUnitID uuid.UUID, email string, includeDeleted bool) (*entity.User, error)
	// FindByEmailOnly retrieves a user by its unique field
	FindByEmailOnly(ctx context.Context, email string, includeDeleted bool) (*entity.User, error)
}

// UserFinderRepository is the GORM implementation of UserFinderRepositoryUseCase.
type UserFinderRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewUserFinderRepository creates a new UserFinderRepository.
func NewUserFinderRepository(db *gorm.DB, cache interfaces.Cacheable) *UserFinderRepository {
	return &UserFinderRepository{
		db:    db,
		cache: cache,
	}
}

// FindByID retrieves a user by its ID.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *UserFinderRepository) FindByID(ctx context.Context, orgUnitID uuid.UUID, id uuid.UUID, includeDeleted bool) (*entity.User, error) {
	var e entity.User

	// Try to get from cache
	cacheKey := fmt.Sprintf(commonCache.UserFindByID, id.String())
	if res, _ := r.cache.Get(cacheKey); res != nil {
		if err := json.Unmarshal(res, &e); err != nil {
			return nil, errors.Wrap(err, "[UserFinderRepository-FindByID] failed to unmarshal user")
		}
		return &e, nil
	}

	// Build query
	query := r.db.WithContext(ctx)
	if includeDeleted {
		query = query.Unscoped()
	}

	var err error
	if orgUnitID == uuid.Nil {
		// orgUnitID not provided → find only by ID
		err = query.First(&e, "id = ?", id).Error
	} else {
		// orgUnitID provided → find by both ID and orgUnitID
		err = query.First(&e, "id = ? AND org_unit_id = ?", id, orgUnitID).Error
	}

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "[UserFinderRepository-FindByID] failed to find user")
	}

	// Cache result
	_ = r.cache.Set(cacheKey, &e, commonCache.OneHour)

	return &e, nil
}

// FindAll retrieves a list of user records with pagination and meta info.
func (r *UserFinderRepository) FindAll(ctx context.Context, orgUnitID uuid.UUID, limit, offset int) ([]*entity.User, *commonResource.Meta, error) {
	var (
		list  []*entity.User
		total int64
	)

	// count total records
	if err := r.db.WithContext(ctx).Model(&entity.User{}).Where("org_unit_id = ?", orgUnitID).Count(&total).Error; err != nil {
		return nil, nil, errors.Wrap(err, "[UserFinderRepository-FindAll] failed to count user records")
	}

	query := r.db.WithContext(ctx).Model(&entity.User{})

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&list).Error; err != nil {
		return nil, nil, errors.Wrap(err, "[UserFinderRepository-FindAll] failed to find list of user")
	}

	// build meta
	meta := commonResource.BuildMeta(total, limit, offset)

	return list, meta, nil
}

// FindByEmail retrieves a user by its email.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *UserFinderRepository) FindByEmail(ctx context.Context, orgUnitID uuid.UUID, email string, includeDeleted bool) (*entity.User, error) {
	var e entity.User

	// find cache
	res, _ := r.cache.Get(fmt.Sprintf(commonCache.UserFindByEmail, email))

	if res != nil {
		if err := json.Unmarshal(res, &e); err != nil {
			return nil, errors.Wrap(err, "[UserFinderRepository-FindByEmail] failed to unmarshal user")
		}

		return &e, nil
	}

	query := r.db.WithContext(ctx)
	if includeDeleted {
		query = query.Unscoped()
	}

	if err := query.First(&e, "email = ? AND org_unit_id = ?", email, orgUnitID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "[UserFinderRepository-FindByEmail] failed to find user")
	}

	_ = r.cache.Set(fmt.Sprintf(commonCache.UserFindByEmail, e.Email), &e, commonCache.OneHour)
	_ = r.cache.Set(fmt.Sprintf(commonCache.UserFindByID, e.ID), &e, commonCache.OneHour)

	return &e, nil
}

// FindByEmailOnly retrieves a user by its email.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *UserFinderRepository) FindByEmailOnly(ctx context.Context, email string, includeDeleted bool) (*entity.User, error) {
	var e entity.User

	// find cache
	res, _ := r.cache.Get(fmt.Sprintf(commonCache.UserFindByEmail, email))

	if res != nil {
		if err := json.Unmarshal(res, &e); err != nil {
			return nil, errors.Wrap(err, "[UserFinderRepository-FindByEmail] failed to unmarshal user")
		}

		return &e, nil
	}

	query := r.db.WithContext(ctx)
	if includeDeleted {
		query = query.Unscoped()
	}

	if err := query.First(&e, "email = ?", email).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "[UserFinderRepository-FindByEmail] failed to find user")
	}

	_ = r.cache.Set(fmt.Sprintf(commonCache.UserFindByEmail, e.Email), &e, commonCache.OneHour)
	_ = r.cache.Set(fmt.Sprintf(commonCache.UserFindByID, e.ID), &e, commonCache.OneHour)

	return &e, nil
}
