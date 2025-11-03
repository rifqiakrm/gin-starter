package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	"gorm.io/gorm"

	"gin-starter/common/errors"
	"gin-starter/config"
	commonEntity "gin-starter/entity"
	"gin-starter/modules/auth/entity"
	"gin-starter/modules/auth/resource"
	"gin-starter/modules/auth/v1/repository"
)

// OrganizationCreator handles creation logic for Organization
type OrganizationCreator struct {
	cfg                 config.Config
	organizationCreator repository.OrganizationCreatorRepositoryUseCase
	organizationFinder  repository.OrganizationFinderRepositoryUseCase
	organizationUpdater repository.OrganizationUpdaterRepositoryUseCase
}

// OrganizationCreatorUseCase defines the creation use case
type OrganizationCreatorUseCase interface {
	CreateOrganization(ctx context.Context, req resource.CreateOrganizationRequest, executorID uuid.UUID) (*entity.Organization, error)
}

// NewOrganizationCreator returns a new OrganizationCreator
func NewOrganizationCreator(
	cfg config.Config,
	organizationCreator repository.OrganizationCreatorRepositoryUseCase,
	organizationFinder repository.OrganizationFinderRepositoryUseCase,
	organizationUpdater repository.OrganizationUpdaterRepositoryUseCase,
) *OrganizationCreator {
	return &OrganizationCreator{
		cfg:                 cfg,
		organizationCreator: organizationCreator,
		organizationFinder:  organizationFinder,
		organizationUpdater: organizationUpdater,
	}
}

// CreateOrganization creates a new Organization
// Handles duplication check and revives soft-deleted records if needed
func (svc *OrganizationCreator) CreateOrganization(ctx context.Context, req resource.CreateOrganizationRequest, executorID uuid.UUID) (*entity.Organization, error) {
	// check if entity already exists (active)
	existing, err := svc.organizationFinder.FindByName(ctx, req.Name, false)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.ErrAlreadyExists
	}

	// check if entity exists but soft-deleted
	deleted, err := svc.organizationFinder.FindByName(ctx, req.Name, true)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	if deleted != nil {
		// revive the entity by resetting DeletedAt
		updated := &entity.Organization{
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

		if err := svc.organizationUpdater.Update(ctx, deleted); err != nil {
			return nil, errors.Wrap(err, errors.ErrInternal)
		}

		return deleted, nil
	}

	// Parse request -> entity
	organization := entity.NewOrganization(req.Name, executorID)

	// otherwise create new
	if err := svc.organizationCreator.Create(ctx, organization); err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return organization, nil
}
