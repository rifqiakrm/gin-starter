package service

import (
	"context"

	"github.com/google/uuid"

	"gin-starter/common/errors"
	"gin-starter/config"
	"gin-starter/modules/auth/entity"
	"gin-starter/modules/auth/resource"
	"gin-starter/modules/auth/v1/repository"
)

// RoleUpdater handles update logic for Role
type RoleUpdater struct {
	cfg         config.Config
	roleFinder  repository.RoleFinderRepositoryUseCase
	roleCreator repository.RoleCreatorRepositoryUseCase
}

// RoleUpdaterUseCase defines the update use case
type RoleUpdaterUseCase interface {
	UpdateRole(ctx context.Context, orgUnitID uuid.UUID, id uuid.UUID, req resource.UpdateRoleRequest, executorID uuid.UUID) (*entity.Role, error)
}

// NewRoleUpdater returns a new RoleUpdater
func NewRoleUpdater(
	cfg config.Config,
	roleFinder repository.RoleFinderRepositoryUseCase,
	roleCreator repository.RoleCreatorRepositoryUseCase,
) *RoleUpdater {
	return &RoleUpdater{
		cfg:         cfg,
		roleFinder:  roleFinder,
		roleCreator: roleCreator,
	}
}

// UpdateRole updates an existing Role
func (svc *RoleUpdater) UpdateRole(ctx context.Context, orgUnitID uuid.UUID, id uuid.UUID, req resource.UpdateRoleRequest, executorID uuid.UUID) (*entity.Role, error) {
	role, err := svc.roleFinder.FindByID(ctx, orgUnitID, id, false)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	if role == nil {
		return nil, errors.ErrRecordNotFound
	}

	perms := make([]*entity.RolesPermission, 0)

	for _, perm := range req.Perms {
		permID, err := uuid.Parse(perm)
		if err != nil {
			return nil, errors.Wrap(err, errors.ErrInternal)
		}
		perms = append(perms, entity.NewRolesPermission(role.ID, permID, executorID))
	}

	if err := svc.roleCreator.CreateOrUpdate(ctx, role, perms); err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return role, nil
}
