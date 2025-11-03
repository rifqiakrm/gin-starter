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

// OrgUnitCreator handles creation logic for OrgUnit
type OrgUnitCreator struct {
	cfg            config.Config
	orgUnitCreator repository.OrgUnitCreatorRepositoryUseCase
	orgUnitFinder  repository.OrgUnitFinderRepositoryUseCase
	orgUnitUpdater repository.OrgUnitUpdaterRepositoryUseCase
}

// OrgUnitCreatorUseCase defines the creation use case
type OrgUnitCreatorUseCase interface {
	CreateOrgUnit(ctx context.Context, orgID uuid.UUID, req resource.CreateOrgUnitRequest, executorID uuid.UUID) (*entity.OrgUnit, error)
}

// NewOrgUnitCreator returns a new OrgUnitCreator
func NewOrgUnitCreator(
	cfg config.Config,
	orgUnitCreator repository.OrgUnitCreatorRepositoryUseCase,
	orgUnitFinder repository.OrgUnitFinderRepositoryUseCase,
	orgUnitUpdater repository.OrgUnitUpdaterRepositoryUseCase,
) *OrgUnitCreator {
	return &OrgUnitCreator{
		cfg:            cfg,
		orgUnitCreator: orgUnitCreator,
		orgUnitFinder:  orgUnitFinder,
		orgUnitUpdater: orgUnitUpdater,
	}
}

// CreateOrgUnit creates a new OrgUnit
// Handles duplication check and revives soft-deleted records if needed
func (svc *OrgUnitCreator) CreateOrgUnit(ctx context.Context, orgID uuid.UUID, req resource.CreateOrgUnitRequest, executorID uuid.UUID) (*entity.OrgUnit, error) {
	// check if entity already exists (active)
	existing, err := svc.orgUnitFinder.FindByName(ctx, orgID, req.Name, false)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.ErrAlreadyExists
	}

	// check if entity exists but soft-deleted
	deleted, err := svc.orgUnitFinder.FindByName(ctx, orgID, req.Name, true)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	if deleted != nil {
		// revive the entity by resetting DeletedAt
		updated := &entity.OrgUnit{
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

		if err := svc.orgUnitUpdater.Update(ctx, deleted); err != nil {
			return nil, errors.Wrap(err, errors.ErrInternal)
		}

		return deleted, nil
	}

	// Parse request -> entity
	orgUnit := entity.NewOrgUnit(orgID, req.Name, executorID)

	// otherwise create new
	if err := svc.orgUnitCreator.Create(ctx, orgUnit); err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return orgUnit, nil
}
