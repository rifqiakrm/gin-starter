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

// RoleFinder handles find logic for Role
type RoleFinder struct {
	cfg            config.Config
	roleFinderRepo repository.RoleFinderRepositoryUseCase
	cloudStorage   interfaces.CloudStorageUseCase
}

// RoleFinderUseCase defines the find use case
type RoleFinderUseCase interface {
	// GetRoleByID retrieves a Role by ID
	GetRoleByID(ctx context.Context, orgUnitID uuid.UUID, id string, executorID uuid.UUID) (*entity.Role, error)
	// GetAllRoles retrieves all roles
	GetAllRoles(ctx context.Context, orgUnitID uuid.UUID, limit, offset int, executorID uuid.UUID) ([]*entity.Role, *commonResource.Meta, error)
}

// NewRoleFinder returns a new RoleFinder
func NewRoleFinder(cfg config.Config, roleFinderRepo repository.RoleFinderRepositoryUseCase, cloudStorage interfaces.CloudStorageUseCase) *RoleFinder {
	return &RoleFinder{cfg: cfg, roleFinderRepo: roleFinderRepo, cloudStorage: cloudStorage}
}

// GetRoleByID retrieves a Role by ID
func (svc *RoleFinder) GetRoleByID(ctx context.Context, orgUnitID uuid.UUID, id string, _ uuid.UUID) (*entity.Role, error) {
	result, err := svc.roleFinderRepo.FindByID(ctx, orgUnitID, uuid.MustParse(id), false)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return result, nil
}

// GetAllRoles retrieves all roles
func (svc *RoleFinder) GetAllRoles(ctx context.Context, orgUnitID uuid.UUID, limit, offset int, _ uuid.UUID) ([]*entity.Role, *commonResource.Meta, error) {
	records, meta, _ := svc.roleFinderRepo.FindAll(ctx, orgUnitID, limit, offset)

	return records, meta, nil
}
