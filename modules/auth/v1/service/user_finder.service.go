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

// UserFinder handles find logic for User
type UserFinder struct {
	cfg          config.Config
	repo         repository.UserFinderRepositoryUseCase
	cloudStorage interfaces.CloudStorageUseCase
}

// UserFinderUseCase defines the find use case
type UserFinderUseCase interface {
	// GetUserByID retrieves a User by ID
	GetUserByID(ctx context.Context, orgUnitID uuid.UUID, id string, executorID uuid.UUID) (*entity.User, error)
	// GetAllUsers retrieves all users
	GetAllUsers(ctx context.Context, orgUnitID uuid.UUID, limit, offset int, executorID uuid.UUID) ([]*entity.User, *commonResource.Meta, error)
}

// NewUserFinder returns a new UserFinder
func NewUserFinder(cfg config.Config, repo repository.UserFinderRepositoryUseCase, cloudStorage interfaces.CloudStorageUseCase) *UserFinder {
	return &UserFinder{cfg: cfg, repo: repo, cloudStorage: cloudStorage}
}

// GetUserByID retrieves a User by ID
func (svc *UserFinder) GetUserByID(ctx context.Context, orgUnitID uuid.UUID, id string, _ uuid.UUID) (*entity.User, error) {
	result, err := svc.repo.FindByID(ctx, orgUnitID, uuid.MustParse(id), false)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return result, nil
}

// GetAllUsers retrieves all users
func (svc *UserFinder) GetAllUsers(ctx context.Context, orgUnitID uuid.UUID, limit, offset int, _ uuid.UUID) ([]*entity.User, *commonResource.Meta, error) {
	records, meta, _ := svc.repo.FindAll(ctx, orgUnitID, limit, offset)

	return records, meta, nil
}
