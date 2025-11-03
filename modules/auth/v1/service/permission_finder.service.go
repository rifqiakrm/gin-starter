package service

import (
	"context"

	"github.com/google/uuid"

	"gin-starter/common/errors"
	"gin-starter/common/interfaces"
	"gin-starter/config"
	"gin-starter/modules/auth/entity"
	"gin-starter/modules/auth/v1/repository"
	commonResource "gin-starter/resource"
)

// PermissionFinder handles find logic for Permission
type PermissionFinder struct {
	cfg          config.Config
	repo         repository.PermissionFinderRepositoryUseCase
	cloudStorage interfaces.CloudStorageUseCase
}

// PermissionFinderUseCase defines the find use case
type PermissionFinderUseCase interface {
	// GetPermissionByID retrieves a Permission by ID
	GetPermissionByID(ctx context.Context, id string, executorID uuid.UUID) (*entity.Permission, error)
	// GetAllPermissions retrieves all permissions
	GetAllPermissions(ctx context.Context, limit, offset int, executorID uuid.UUID) ([]*entity.Permission, *commonResource.Meta, error)
}

// NewPermissionFinder returns a new PermissionFinder
func NewPermissionFinder(cfg config.Config, repo repository.PermissionFinderRepositoryUseCase, cloudStorage interfaces.CloudStorageUseCase) *PermissionFinder {
	return &PermissionFinder{cfg: cfg, repo: repo, cloudStorage: cloudStorage}
}

// GetPermissionByID retrieves a Permission by ID
func (svc *PermissionFinder) GetPermissionByID(ctx context.Context, id string, _ uuid.UUID) (*entity.Permission, error) {
	result, err := svc.repo.FindByID(ctx, uuid.MustParse(id), false)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return result, nil
}

// GetAllPermissions retrieves all permissions
func (svc *PermissionFinder) GetAllPermissions(ctx context.Context, limit, offset int, _ uuid.UUID) ([]*entity.Permission, *commonResource.Meta, error) {
	records, meta, _ := svc.repo.FindAll(ctx, limit, offset)

	return records, meta, nil
}
