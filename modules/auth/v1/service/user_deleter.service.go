package service

import (
	"context"

	"github.com/google/uuid"

	"gin-starter/common/errors"
	"gin-starter/config"
	"gin-starter/modules/auth/v1/repository"
)

// UserDeleter handles delete logic for User
type UserDeleter struct {
	cfg  config.Config
	repo repository.UserDeleterRepositoryUseCase
}

// UserDeleterUseCase defines the delete use case
type UserDeleterUseCase interface {
	// DeleteUserByID deletes a User by ID
	DeleteUserByID(ctx context.Context, orgUnitID uuid.UUID, id string, executorID uuid.UUID) error
}

// NewUserDeleter returns a new UserDeleter
func NewUserDeleter(cfg config.Config, repo repository.UserDeleterRepositoryUseCase) *UserDeleter {
	return &UserDeleter{cfg: cfg, repo: repo}
}

// DeleteUserByID deletes a User by ID
func (svc *UserDeleter) DeleteUserByID(ctx context.Context, _ uuid.UUID, id string, executorID uuid.UUID) error {
	if err := svc.repo.Delete(ctx, uuid.MustParse(id), executorID); err != nil {
		return errors.Wrap(err, errors.ErrInternal)
	}
	return nil
}
