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

// OrgUnitDeleterRepositoryUseCase defines the interface for soft-deleting org_unit records.
type OrgUnitDeleterRepositoryUseCase interface {
	// Delete performs a soft-delete by updating deleted_by and deleted_at fields.
	Delete(ctx context.Context, id, deletedBy uuid.UUID) error
}

// OrgUnitDeleterRepository is the GORM implementation of OrgUnitDeleterRepository.
type OrgUnitDeleterRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewOrgUnitDeleterRepository creates a new OrgUnitDeleterRepository.
func NewOrgUnitDeleterRepository(db *gorm.DB, cache interfaces.Cacheable) *OrgUnitDeleterRepository {
	return &OrgUnitDeleterRepository{
		db:    db,
		cache: cache,
	}
}

// Delete performs a soft-delete by updating deleted_by and deleted_at fields.
func (r *OrgUnitDeleterRepository) Delete(ctx context.Context, id, deletedBy uuid.UUID) error {
	if err := r.db.WithContext(ctx).
		Model(&entity.OrgUnit{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"deleted_by": deletedBy,
			"updated_at": time.Now(),
			"deleted_at": time.Now(),
		}).Error; err != nil {
		return errors.Wrap(err, "[OrgUnitDeleterRepository-Delete] failed to delete org_unit")
	}
	return nil
}
