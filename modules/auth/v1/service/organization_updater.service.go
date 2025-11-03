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

// OrganizationUpdater handles update logic for Organization
type OrganizationUpdater struct {
	cfg                 config.Config
	organizationFinder  repository.OrganizationFinderRepositoryUseCase
	organizationUpdater repository.OrganizationUpdaterRepositoryUseCase
}

// OrganizationUpdaterUseCase defines the update use case
type OrganizationUpdaterUseCase interface {
	UpdateOrganization(ctx context.Context, id uuid.UUID, req resource.UpdateOrganizationRequest, executorID uuid.UUID) (*entity.Organization, error)
}

// NewOrganizationUpdater returns a new OrganizationUpdater
func NewOrganizationUpdater(
	cfg config.Config,
	organizationFinder repository.OrganizationFinderRepositoryUseCase,
	organizationUpdater repository.OrganizationUpdaterRepositoryUseCase,
) *OrganizationUpdater {
	return &OrganizationUpdater{
		cfg:                 cfg,
		organizationFinder:  organizationFinder,
		organizationUpdater: organizationUpdater,
	}
}

// UpdateOrganization updates an existing Organization
func (svc *OrganizationUpdater) UpdateOrganization(ctx context.Context, id uuid.UUID, req resource.UpdateOrganizationRequest, executorID uuid.UUID) (*entity.Organization, error) {
	organization, err := svc.organizationFinder.FindByID(ctx, id, false)
	if err != nil {
		return nil, err
	}

	updated := &entity.Organization{
		ID:   id,
		Name: req.Name,
		Auditable: commonEntity.Auditable{
			UpdatedBy: sqlconv.StringToNullString(executorID.String()),
		},
	}

	// copy values into the existing entity
	if err := copier.CopyWithOption(&organization, &updated, copier.Option{
		IgnoreEmpty: true, // avoids overwriting with zero values
		DeepCopy:    true,
	}); err != nil {
		return nil, err
	}

	if err := svc.organizationUpdater.Update(ctx, organization); err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return organization, nil
}
