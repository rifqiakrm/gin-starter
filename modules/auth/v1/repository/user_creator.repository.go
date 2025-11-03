package repository

import (
	"context"

	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
)

// UserCreatorRepositoryUseCase defines the interface for creating user records.
type UserCreatorRepositoryUseCase interface {
	// Create inserts a new user into the database.
	Create(
		ctx context.Context,
		e *entity.User,
		roles []*entity.UserRole,
		perms []*entity.UserPermission,
	) error
}

// UserCreatorRepository is the GORM implementation of UserCreatorRepository.
type UserCreatorRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewUserCreatorRepository creates a new UserCreatorRepository.
func NewUserCreatorRepository(db *gorm.DB, cache interfaces.Cacheable) *UserCreatorRepository {
	return &UserCreatorRepository{
		db:    db,
		cache: cache,
	}
}

// Create inserts a new user and its related roles and permissions into the database transactionally.
func (r *UserCreatorRepository) Create(
	ctx context.Context,
	e *entity.User,
	roles []*entity.UserRole,
	perms []*entity.UserPermission,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Create user
		if err := tx.Create(e).Error; err != nil {
			return errors.Wrap(err, "[UserCreatorRepository-Create] failed to create user")
		}

		// Assign UserID
		for _, r := range roles {
			r.UserID = e.ID
		}
		for _, p := range perms {
			p.UserID = e.ID
		}

		// Create roles if any
		if len(roles) > 0 {
			if err := tx.Create(&roles).Error; err != nil {
				return errors.Wrap(err, "[UserCreatorRepository-Create] failed to create user roles")
			}
		}

		// Create permissions if any
		if len(perms) > 0 {
			if err := tx.Create(&perms).Error; err != nil {
				return errors.Wrap(err, "[UserCreatorRepository-Create] failed to create user permissions")
			}
		}

		return nil
	})
}
