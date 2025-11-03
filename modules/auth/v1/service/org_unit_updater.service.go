package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"

	"gin-starter/common/errors"
	"gin-starter/common/sqlconv"
	"gin-starter/config"
	commonEntity "gin-starter/entity"
	"gin-starter/modules/auth/entity"
	"gin-starter/modules/auth/resource"
	"gin-starter/modules/auth/v1/repository"
)

// OrgUnitUpdater handles update logic for OrgUnit
type OrgUnitUpdater struct {
	cfg            config.Config
	orgUnitFinder  repository.OrgUnitFinderRepositoryUseCase
	orgUnitUpdater repository.OrgUnitUpdaterRepositoryUseCase
}

// OrgUnitUpdaterUseCase defines the update use case
type OrgUnitUpdaterUseCase interface {
	UpdateOrgUnit(ctx context.Context, id uuid.UUID, req resource.UpdateOrgUnitRequest, executorID uuid.UUID) (*entity.OrgUnit, error)
}

// NewOrgUnitUpdater returns a new OrgUnitUpdater
func NewOrgUnitUpdater(
	cfg config.Config,
	orgUnitFinder repository.OrgUnitFinderRepositoryUseCase,
	orgUnitUpdater repository.OrgUnitUpdaterRepositoryUseCase,
) *OrgUnitUpdater {
	return &OrgUnitUpdater{
		cfg:            cfg,
		orgUnitFinder:  orgUnitFinder,
		orgUnitUpdater: orgUnitUpdater,
	}
}

// UpdateOrgUnit updates an existing OrgUnit
func (svc *OrgUnitUpdater) UpdateOrgUnit(ctx context.Context, id uuid.UUID, req resource.UpdateOrgUnitRequest, executorID uuid.UUID) (*entity.OrgUnit, error) {
	orgUnit, err := svc.orgUnitFinder.FindByID(ctx, id, false)
	if err != nil {
		return nil, err
	}

	updated := &entity.OrgUnit{
		ID: id,

		Name: req.Name,
		Auditable: commonEntity.Auditable{
			UpdatedBy: sqlconv.StringToNullString(executorID.String()),
		},
	}

	// copy values into the existing entity
	if err := copier.CopyWithOption(&orgUnit, &updated, copier.Option{
		IgnoreEmpty: true, // avoids overwriting with zero values
		DeepCopy:    true,
	}); err != nil {
		return nil, err
	}

	if err := svc.orgUnitUpdater.Update(ctx, orgUnit); err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return orgUnit, nil
}
