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

// OrganizationFinder handles find logic for Organization
type OrganizationFinder struct {
	cfg          config.Config
	repo         repository.OrganizationFinderRepositoryUseCase
	cloudStorage interfaces.CloudStorageUseCase
}

// OrganizationFinderUseCase defines the find use case
type OrganizationFinderUseCase interface {
	// GetOrganizationByID retrieves a Organization by ID
	GetOrganizationByID(ctx context.Context, id string, executorID uuid.UUID) (*entity.Organization, error)
	// GetAllOrganizations retrieves all organizations
	GetAllOrganizations(ctx context.Context, limit, offset int, executorID uuid.UUID) ([]*entity.Organization, *commonResource.Meta, error)
}

// NewOrganizationFinder returns a new OrganizationFinder
func NewOrganizationFinder(cfg config.Config, repo repository.OrganizationFinderRepositoryUseCase, cloudStorage interfaces.CloudStorageUseCase) *OrganizationFinder {
	return &OrganizationFinder{cfg: cfg, repo: repo, cloudStorage: cloudStorage}
}

// GetOrganizationByID retrieves a Organization by ID
func (svc *OrganizationFinder) GetOrganizationByID(ctx context.Context, id string, _ uuid.UUID) (*entity.Organization, error) {
	result, err := svc.repo.FindByID(ctx, uuid.MustParse(id), false)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return result, nil
}

// GetAllOrganizations retrieves all organizations
func (svc *OrganizationFinder) GetAllOrganizations(ctx context.Context, limit, offset int, _ uuid.UUID) ([]*entity.Organization, *commonResource.Meta, error) {
	records, meta, _ := svc.repo.FindAll(ctx, limit, offset)

	return records, meta, nil
}
