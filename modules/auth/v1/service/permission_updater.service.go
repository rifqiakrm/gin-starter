package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"

	"gin-starter/common/errors"
	"gin-starter/common/sqlconv"
	"gin-starter/config"
	commonEntity "gin-starter/entity"
	"gin-starter/modules/auth/entity"
	"gin-starter/modules/auth/resource"
	"gin-starter/modules/auth/v1/repository"
)

// PermissionUpdater handles update logic for Permission
type PermissionUpdater struct {
	cfg               config.Config
	permissionFinder  repository.PermissionFinderRepositoryUseCase
	permissionUpdater repository.PermissionUpdaterRepositoryUseCase
}

// PermissionUpdaterUseCase defines the update use case
type PermissionUpdaterUseCase interface {
	UpdatePermission(ctx context.Context, id uuid.UUID, req resource.UpdatePermissionRequest, executorID uuid.UUID) (*entity.Permission, error)
}

// NewPermissionUpdater returns a new PermissionUpdater
func NewPermissionUpdater(
	cfg config.Config,
	permissionFinder repository.PermissionFinderRepositoryUseCase,
	permissionUpdater repository.PermissionUpdaterRepositoryUseCase,
) *PermissionUpdater {
	return &PermissionUpdater{
		cfg:               cfg,
		permissionFinder:  permissionFinder,
		permissionUpdater: permissionUpdater,
	}
}

// UpdatePermission updates an existing Permission
func (svc *PermissionUpdater) UpdatePermission(ctx context.Context, id uuid.UUID, req resource.UpdatePermissionRequest, executorID uuid.UUID) (*entity.Permission, error) {
	permission, err := svc.permissionFinder.FindByID(ctx, id, false)
	if err != nil {
		return nil, err
	}

	updated := &entity.Permission{
		ID:          id,
		Key:         req.Key,
		Description: sqlconv.StringToNullString(req.Description),
		Auditable: commonEntity.Auditable{
			UpdatedBy: sqlconv.StringToNullString(executorID.String()),
		},
	}

	// copy values into the existing entity
	if err := copier.CopyWithOption(&permission, &updated, copier.Option{
		IgnoreEmpty: true, // avoids overwriting with zero values
		DeepCopy:    true,
	}); err != nil {
		return nil, err
	}

	if err := svc.permissionUpdater.Update(ctx, permission); err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return permission, nil
}
