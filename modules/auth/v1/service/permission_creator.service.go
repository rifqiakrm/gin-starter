package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"gin-starter/common/errors"
	"gin-starter/config"
	"gin-starter/modules/auth/entity"
	"gin-starter/modules/auth/resource"
	"gin-starter/modules/auth/v1/repository"
)

// PermissionCreator handles creation logic for Permission
type PermissionCreator struct {
	cfg               config.Config
	permissionCreator repository.PermissionCreatorRepositoryUseCase
	permissionFinder  repository.PermissionFinderRepositoryUseCase
	permissionUpdater repository.PermissionUpdaterRepositoryUseCase
}

// PermissionCreatorUseCase defines the creation use case
type PermissionCreatorUseCase interface {
	CreatePermission(ctx context.Context, req resource.CreatePermissionRequest, executorID uuid.UUID) ([]*entity.Permission, error)
}

// NewPermissionCreator returns a new PermissionCreator
func NewPermissionCreator(
	cfg config.Config,
	permissionCreator repository.PermissionCreatorRepositoryUseCase,
	permissionFinder repository.PermissionFinderRepositoryUseCase,
	permissionUpdater repository.PermissionUpdaterRepositoryUseCase,
) *PermissionCreator {
	return &PermissionCreator{
		cfg:               cfg,
		permissionCreator: permissionCreator,
		permissionFinder:  permissionFinder,
		permissionUpdater: permissionUpdater,
	}
}

// CreatePermission creates or revives permissions depending on their state.
func (svc *PermissionCreator) CreatePermission(ctx context.Context, req resource.CreatePermissionRequest, executorID uuid.UUID) ([]*entity.Permission, error) {
	// Build the input list
	keys := make([]string, 0, len(req.Perms))
	permissions := make([]*entity.Permission, 0, len(req.Perms))
	for _, v := range req.Perms {
		keys = append(keys, v.Key)
		permissions = append(permissions, entity.NewPermission(v.Key, v.Description, executorID))
	}

	// 1️⃣ Check existing active permissions
	existing, err := svc.permissionFinder.FindByKeys(ctx, keys, false)
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		return nil, errors.ErrAlreadyExists
	}

	// 2️⃣ Check for soft-deleted permissions
	deleted, err := svc.permissionFinder.FindByKeys(ctx, keys, true)
	if err != nil {
		return nil, err
	}

	// Collect keys of deleted ones
	deletedKeys := make([]string, 0, len(deleted))
	for _, v := range deleted {
		deletedKeys = append(deletedKeys, v.Key)
	}

	// 3️⃣ Find which keys are *not deleted* → need to be newly created
	diff := difference(keys, deletedKeys)

	created := make([]*entity.Permission, 0)
	revived := make([]*entity.Permission, 0)

	// 4️⃣ Revive deleted ones
	if len(deleted) > 0 {
		for _, p := range deleted {
			p.DeletedAt.Valid = false
			p.DeletedAt.Time = time.Time{} // reset deletion
			revived = append(revived, p)
		}

		if err := svc.permissionUpdater.Update(ctx, revived); err != nil {
			return nil, errors.Wrap(err, errors.ErrInternal)
		}
	}

	// 5️⃣ Create new ones for diff
	if len(diff) > 0 {
		newPerms := make([]*entity.Permission, 0, len(diff))
		for _, v := range permissions {
			for _, key := range diff {
				if v.Key == key {
					newPerms = append(newPerms, v)
					break
				}
			}
		}

		if err := svc.permissionCreator.Create(ctx, newPerms); err != nil {
			return nil, errors.Wrap(err, errors.ErrInternal)
		}
		created = newPerms
	}

	// 6️⃣ Return both revived + created
	return append(revived, created...), nil
}

func difference(a, b []string) []string {
	// put all elements of b into a map
	m := make(map[string]bool)
	for _, val := range b {
		m[val] = true
	}

	// find elements in a that are not in b
	var diff []string
	for _, val := range a {
		if !m[val] {
			diff = append(diff, val)
		}
	}

	return diff
}
