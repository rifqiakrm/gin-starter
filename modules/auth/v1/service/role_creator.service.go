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

// RoleCreator handles creation logic for Role
type RoleCreator struct {
	cfg         config.Config
	roleCreator repository.RoleCreatorRepositoryUseCase
	roleFinder  repository.RoleFinderRepositoryUseCase
	roleUpdater repository.RoleUpdaterRepositoryUseCase
}

// RoleCreatorUseCase defines the creation use case
type RoleCreatorUseCase interface {
	CreateRole(ctx context.Context, orgUnitID uuid.UUID, req resource.CreateRoleRequest, executorID uuid.UUID) (*entity.Role, error)
}

// NewRoleCreator returns a new RoleCreator
func NewRoleCreator(
	cfg config.Config,
	roleCreator repository.RoleCreatorRepositoryUseCase,
	roleFinder repository.RoleFinderRepositoryUseCase,
	roleUpdater repository.RoleUpdaterRepositoryUseCase,
) *RoleCreator {
	return &RoleCreator{
		cfg:         cfg,
		roleCreator: roleCreator,
		roleFinder:  roleFinder,
		roleUpdater: roleUpdater,
	}
}

// CreateRole creates a new Role
// Handles duplication check and revives soft-deleted records if needed
func (svc *RoleCreator) CreateRole(ctx context.Context, orgUnitID uuid.UUID, req resource.CreateRoleRequest, executorID uuid.UUID) (*entity.Role, error) {
	// Parse request -> entity
	role := entity.NewRole(orgUnitID, req.Name, req.Description, executorID)

	rolePermissions := make([]*entity.RolesPermission, 0)

	for _, v := range req.Perms {
		if err := uuid.Validate(v); err != nil {
			return nil, errors.Wrap(err, errors.ErrInvalidUUID)
		}
		rolePermissions = append(rolePermissions, entity.NewRolesPermission(role.ID, uuid.MustParse(v), executorID))
	}

	// check if entity already exists (active)
	existing, err := svc.roleFinder.FindByName(ctx, orgUnitID, req.Name, false)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.ErrAlreadyExists
	}

	// otherwise create new
	if err := svc.roleCreator.CreateOrUpdate(ctx, role, rolePermissions); err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return role, nil
}
