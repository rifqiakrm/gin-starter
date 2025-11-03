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

// OrgUnitFinder handles find logic for OrgUnit
type OrgUnitFinder struct {
	cfg          config.Config
	repo         repository.OrgUnitFinderRepositoryUseCase
	cloudStorage interfaces.CloudStorageUseCase
}

// OrgUnitFinderUseCase defines the find use case
type OrgUnitFinderUseCase interface {
	// GetOrgUnitByID retrieves a OrgUnit by ID
	GetOrgUnitByID(ctx context.Context, orgID uuid.UUID, id string, executorID uuid.UUID) (*entity.OrgUnit, error)
	// GetAllOrgUnits retrieves all org_units
	GetAllOrgUnits(ctx context.Context, orgID uuid.UUID, limit, offset int, executorID uuid.UUID) ([]*entity.OrgUnit, *commonResource.Meta, error)
}

// NewOrgUnitFinder returns a new OrgUnitFinder
func NewOrgUnitFinder(cfg config.Config, repo repository.OrgUnitFinderRepositoryUseCase, cloudStorage interfaces.CloudStorageUseCase) *OrgUnitFinder {
	return &OrgUnitFinder{cfg: cfg, repo: repo, cloudStorage: cloudStorage}
}

// GetOrgUnitByID retrieves a OrgUnit by ID
func (svc *OrgUnitFinder) GetOrgUnitByID(ctx context.Context, _ uuid.UUID, id string, _ uuid.UUID) (*entity.OrgUnit, error) {
	result, err := svc.repo.FindByID(ctx, uuid.MustParse(id), false)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return result, nil
}

// GetAllOrgUnits retrieves all org_units
func (svc *OrgUnitFinder) GetAllOrgUnits(ctx context.Context, orgID uuid.UUID, limit, offset int, _ uuid.UUID) ([]*entity.OrgUnit, *commonResource.Meta, error) {
	records, meta, _ := svc.repo.FindAll(ctx, orgID, limit, offset)

	return records, meta, nil
}
