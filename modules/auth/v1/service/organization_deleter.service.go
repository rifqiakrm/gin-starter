package service

import (
	"context"

	"github.com/google/uuid"

	"gin-starter/common/errors"
	"gin-starter/config"
	"gin-starter/modules/auth/v1/repository"
)

// OrganizationDeleter handles delete logic for Organization
type OrganizationDeleter struct {
	cfg  config.Config
	repo repository.OrganizationDeleterRepositoryUseCase
}

// OrganizationDeleterUseCase defines the delete use case
type OrganizationDeleterUseCase interface {
	// DeleteOrganizationByID deletes a Organization by ID
	DeleteOrganizationByID(ctx context.Context, orgUnitID uuid.UUID, id string, executorID uuid.UUID) error
}

// NewOrganizationDeleter returns a new OrganizationDeleter
func NewOrganizationDeleter(cfg config.Config, repo repository.OrganizationDeleterRepositoryUseCase) *OrganizationDeleter {
	return &OrganizationDeleter{cfg: cfg, repo: repo}
}

// DeleteOrganizationByID deletes a Organization by ID
func (svc *OrganizationDeleter) DeleteOrganizationByID(ctx context.Context, _ uuid.UUID, id string, executorID uuid.UUID) error {
	if err := svc.repo.Delete(ctx, uuid.MustParse(id), executorID); err != nil {
		return errors.Wrap(err, errors.ErrInternal)
	}
	return nil
}
