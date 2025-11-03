package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"

	"gin-starter/common/errors"
	"gin-starter/common/interfaces"
	"gin-starter/common/sqlconv"
	"gin-starter/config"
	commonEntity "gin-starter/entity"
	"gin-starter/modules/auth/entity"
	"gin-starter/modules/auth/resource"
	"gin-starter/modules/auth/v1/repository"
)

// UserUpdater handles update logic for User
type UserUpdater struct {
	cfg          config.Config
	userFinder   repository.UserFinderRepositoryUseCase
	userUpdater  repository.UserUpdaterRepositoryUseCase
	cloudStorage interfaces.CloudStorageUseCase
}

// UserUpdaterUseCase defines the update use case
type UserUpdaterUseCase interface {
	UpdateUser(ctx context.Context, orgUnitID uuid.UUID, id uuid.UUID, req resource.UpdateUserRequest, executorID uuid.UUID) (*entity.User, error)
}

// NewUserUpdater returns a new UserUpdater
func NewUserUpdater(
	cfg config.Config,
	userFinder repository.UserFinderRepositoryUseCase,
	userUpdater repository.UserUpdaterRepositoryUseCase,
	cloudStorage interfaces.CloudStorageUseCase,
) *UserUpdater {
	return &UserUpdater{
		cfg:          cfg,
		userFinder:   userFinder,
		userUpdater:  userUpdater,
		cloudStorage: cloudStorage,
	}
}

// UpdateUser updates an existing User
func (svc *UserUpdater) UpdateUser(ctx context.Context, orgUnitID uuid.UUID, id uuid.UUID, req resource.UpdateUserRequest, executorID uuid.UUID) (*entity.User, error) {
	user, err := svc.userFinder.FindByID(ctx, orgUnitID, id, false)
	if err != nil {
		return nil, err
	}

	updated := &entity.User{
		ID:          id,
		Name:        req.Name,
		Email:       req.Email,
		DOB:         sqlconv.StringToNullTime(req.DOB),
		PhoneNumber: sqlconv.StringToNullString(req.PhoneNumber),
		Photo:       sqlconv.StringToNullString(req.Photo),
		Auditable: commonEntity.Auditable{
			UpdatedBy: sqlconv.StringToNullString(executorID.String()),
		},
	}

	// copy values into the existing entity
	if err := copier.CopyWithOption(&user, &updated, copier.Option{
		IgnoreEmpty: true, // avoids overwriting with zero values
		DeepCopy:    true,
	}); err != nil {
		return nil, err
	}

	if err := svc.userUpdater.Update(ctx, user); err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return user, nil
}
