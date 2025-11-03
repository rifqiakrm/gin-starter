package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/cache"
	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
)

// UserDeleterRepositoryUseCase defines the interface for soft-deleting user records.
type UserDeleterRepositoryUseCase interface {
	// Delete performs a soft-delete by updating deleted_by and deleted_at fields.
	Delete(ctx context.Context, id, deletedBy uuid.UUID) error
}

// UserDeleterRepository is the GORM implementation of UserDeleterRepository.
type UserDeleterRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewUserDeleterRepository creates a new UserDeleterRepository.
func NewUserDeleterRepository(db *gorm.DB, cache interfaces.Cacheable) *UserDeleterRepository {
	return &UserDeleterRepository{
		db:    db,
		cache: cache,
	}
}

// Delete performs a soft-delete by updating deleted_by and deleted_at fields.
// It first finds the user to retrieve the email for cache/token cleanup.
func (r *UserDeleterRepository) Delete(ctx context.Context, id, deletedBy uuid.UUID) error {
	var user entity.User

	// Step 1: Find the user first
	if err := r.db.WithContext(ctx).
		Select("id, email").
		Unscoped().
		Where("id = ?", id).
		First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.Wrap(err, "[UserDeleterRepository-Delete] user not found")
		}
		return errors.Wrap(err, "[UserDeleterRepository-Delete] failed to find user before delete")
	}

	// Step 2: Perform soft delete
	if err := r.db.WithContext(ctx).
		Model(&entity.User{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"deleted_by": deletedBy,
			"updated_at": time.Now(),
			"deleted_at": time.Now(),
		}).Error; err != nil {
		return errors.Wrap(err, "[UserDeleterRepository-Delete] failed to soft delete user")
	}

	// Step 3: Clean up caches/tokens
	_ = r.cache.Remove(fmt.Sprintf(cache.UserFindByEmail, user.Email))
	_ = r.cache.Remove(fmt.Sprintf(cache.UserFindByID, id.String()))

	return nil
}
