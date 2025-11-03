package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
)

// OrganizationDeleterRepositoryUseCase defines the interface for soft-deleting organization records.
type OrganizationDeleterRepositoryUseCase interface {
	// Delete performs a soft-delete by updating deleted_by and deleted_at fields.
	Delete(ctx context.Context, id, deletedBy uuid.UUID) error
}

// OrganizationDeleterRepository is the GORM implementation of OrganizationDeleterRepository.
type OrganizationDeleterRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewOrganizationDeleterRepository creates a new OrganizationDeleterRepository.
func NewOrganizationDeleterRepository(db *gorm.DB, cache interfaces.Cacheable) *OrganizationDeleterRepository {
	return &OrganizationDeleterRepository{
		db:    db,
		cache: cache,
	}
}

// Delete performs a soft-delete by updating deleted_by and deleted_at fields.
func (r *OrganizationDeleterRepository) Delete(ctx context.Context, id, deletedBy uuid.UUID) error {
	if err := r.db.WithContext(ctx).
		Model(&entity.Organization{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"deleted_by": deletedBy,
			"updated_at": time.Now(),
			"deleted_at": time.Now(),
		}).Error; err != nil {
		return errors.Wrap(err, "[OrganizationDeleterRepository-Delete] failed to delete organization")
	}
	return nil
}
