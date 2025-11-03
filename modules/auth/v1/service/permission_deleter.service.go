package service

import (
	"context"

	"github.com/google/uuid"

	"gin-starter/common/errors"
	"gin-starter/config"
	"gin-starter/modules/auth/v1/repository"
)

// PermissionDeleter handles delete logic for Permission
type PermissionDeleter struct {
	cfg  config.Config
	repo repository.PermissionDeleterRepositoryUseCase
}

// PermissionDeleterUseCase defines the delete use case
type PermissionDeleterUseCase interface {
	// DeletePermissionByID deletes a Permission by ID
	DeletePermissionByID(ctx context.Context, id string, executorID uuid.UUID) error
}

// NewPermissionDeleter returns a new PermissionDeleter
func NewPermissionDeleter(cfg config.Config, repo repository.PermissionDeleterRepositoryUseCase) *PermissionDeleter {
	return &PermissionDeleter{cfg: cfg, repo: repo}
}

// DeletePermissionByID deletes a Permission by ID
func (svc *PermissionDeleter) DeletePermissionByID(ctx context.Context, id string, executorID uuid.UUID) error {
	if err := svc.repo.Delete(ctx, uuid.MustParse(id), executorID); err != nil {
		return errors.Wrap(err, errors.ErrInternal)
	}
	return nil
}
