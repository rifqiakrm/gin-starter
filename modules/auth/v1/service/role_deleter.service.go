package service

import (
	"context"

	"github.com/google/uuid"

	"gin-starter/common/errors"
	"gin-starter/config"
	"gin-starter/modules/auth/v1/repository"
)

// RoleDeleter handles delete logic for Role
type RoleDeleter struct {
	cfg  config.Config
	repo repository.RoleDeleterRepositoryUseCase
}

// RoleDeleterUseCase defines the delete use case
type RoleDeleterUseCase interface {
	// DeleteRoleByID deletes a Role by ID
	DeleteRoleByID(ctx context.Context, orgUnitID uuid.UUID, id string, executorID uuid.UUID) error
}

// NewRoleDeleter returns a new RoleDeleter
func NewRoleDeleter(cfg config.Config, repo repository.RoleDeleterRepositoryUseCase) *RoleDeleter {
	return &RoleDeleter{cfg: cfg, repo: repo}
}

// DeleteRoleByID deletes a Role by ID
func (svc *RoleDeleter) DeleteRoleByID(ctx context.Context, _ uuid.UUID, id string, executorID uuid.UUID) error {
	if err := svc.repo.Delete(ctx, uuid.MustParse(id), executorID); err != nil {
		return errors.Wrap(err, errors.ErrInternal)
	}
	return nil
}
