package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	"gorm.io/gorm"

	"gin-starter/common/errors"
	"gin-starter/common/interfaces"
	"gin-starter/common/sqlconv"
	"gin-starter/config"
	commonEntity "gin-starter/entity"
	"gin-starter/modules/auth/entity"
	"gin-starter/modules/auth/resource"
	"gin-starter/modules/auth/v1/repository"
)

// UserCreator handles creation logic for User
type UserCreator struct {
	cfg                   config.Config
	userCreator           repository.UserCreatorRepositoryUseCase
	userFinder            repository.UserFinderRepositoryUseCase
	userUpdater           repository.UserUpdaterRepositoryUseCase
	userRoleCreator       repository.UserRoleCreatorRepositoryUseCase
	userPermissionCreator repository.UserPermissionCreatorRepositoryUseCase
	cloudStorage          interfaces.CloudStorageUseCase
}

// UserCreatorUseCase defines the creation use case
type UserCreatorUseCase interface {
	CreateUser(ctx context.Context, orgUnitID uuid.UUID, req resource.CreateUserRequest, executorID uuid.UUID) (*entity.User, error)
}

// NewUserCreator returns a new UserCreator
func NewUserCreator(
	cfg config.Config,
	userCreator repository.UserCreatorRepositoryUseCase,
	userFinder repository.UserFinderRepositoryUseCase,
	userUpdater repository.UserUpdaterRepositoryUseCase,
	userRoleCreator repository.UserRoleCreatorRepositoryUseCase,
	userPermissionCreator repository.UserPermissionCreatorRepositoryUseCase,
	cloudStorage interfaces.CloudStorageUseCase,
) *UserCreator {
	return &UserCreator{
		cfg:                   cfg,
		userCreator:           userCreator,
		userFinder:            userFinder,
		userUpdater:           userUpdater,
		userRoleCreator:       userRoleCreator,
		userPermissionCreator: userPermissionCreator,
		cloudStorage:          cloudStorage,
	}
}

// CreateUser creates a new User
// Handles duplication check and revives soft-deleted records if needed
func (svc *UserCreator) CreateUser(ctx context.Context, orgUnitID uuid.UUID, req resource.CreateUserRequest, executorID uuid.UUID) (*entity.User, error) {
	// check if entity already exists (active)
	existing, err := svc.userFinder.FindByEmail(ctx, orgUnitID, req.Email, false) // customize FindByEmail for each entity (e.g., email for User)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.ErrAlreadyExists
	}

	// check if entity exists but soft-deleted
	deleted, err := svc.userFinder.FindByEmail(ctx, orgUnitID, req.Email, true)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	if deleted != nil {
		// revive the entity by resetting DeletedAt
		updated := &entity.User{
			Auditable: commonEntity.Auditable{
				DeletedAt: gorm.DeletedAt{
					Time:  time.Now(),
					Valid: false,
				},
			},
		}

		if err := copier.CopyWithOption(&deleted, &updated, copier.Option{
			IgnoreEmpty: true,
			DeepCopy:    true,
		}); err != nil {
			return nil, errors.Wrap(err, errors.ErrInternal)
		}

		if err := svc.userUpdater.Update(ctx, deleted); err != nil {
			return nil, errors.Wrap(err, errors.ErrInternal)
		}

		// check uuid on roles and perms
		roles := make([]*entity.UserRole, 0)

		for _, role := range req.Roles {
			roleID, err := uuid.Parse(role)

			if err != nil {
				return nil, errors.Wrap(err, errors.ErrInvalidArgument)
			}

			roles = append(roles, entity.NewUserRole(deleted.ID, roleID, executorID))
		}

		perms := make([]*entity.UserPermission, 0)

		for _, perm := range req.ExtraPerms {
			permID, err := uuid.Parse(perm)

			if err != nil {
				return nil, errors.Wrap(err, errors.ErrInvalidArgument)
			}

			perms = append(perms, entity.NewUserPermission(deleted.ID, permID, executorID))
		}

		if err := svc.userRoleCreator.CreateOrUpdate(ctx, deleted.ID, roles); err != nil {
			return nil, errors.Wrap(err, errors.ErrInternal)
		}

		if err := svc.userPermissionCreator.CreateOrUpdate(ctx, deleted.ID, perms); err != nil {
			return nil, errors.Wrap(err, errors.ErrInternal)
		}

		return deleted, nil
	}

	// Parse request -> entity
	user := entity.NewUser(
		orgUnitID,
		req.EmployeeID,
		req.Name,
		req.Email,
		req.Password,
		req.Address,
		req.DOB,
		req.Photo,
		req.PhoneNumber,
		executorID,
	)

	// check uuid on roles and perms
	roles := make([]*entity.UserRole, 0)

	for _, role := range req.Roles {
		roleID, err := uuid.Parse(role)

		if err != nil {
			return nil, errors.Wrap(err, errors.ErrInvalidArgument)
		}

		roles = append(roles, entity.NewUserRole(user.ID, roleID, executorID))
	}

	perms := make([]*entity.UserPermission, 0)

	for _, perm := range req.ExtraPerms {
		permID, err := uuid.Parse(perm)

		if err != nil {
			return nil, errors.Wrap(err, errors.ErrInvalidArgument)
		}

		perms = append(perms, entity.NewUserPermission(user.ID, permID, executorID))
	}

	// otherwise create new
	if err := svc.userCreator.Create(ctx, user, roles, perms); err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	path, _ := svc.cloudStorage.GetPresignedURL(ctx, req.Photo)

	if path != "" {
		user.Photo = sqlconv.StringToNullString(path)
	}

	return user, nil
}
