package service

import (
	"context"

	"github.com/google/uuid"

	"gin-starter/common/errors"
	"gin-starter/config"
	"gin-starter/modules/auth/v1/repository"
)

// OrgUnitDeleter handles delete logic for OrgUnit
type OrgUnitDeleter struct {
	cfg  config.Config
	repo repository.OrgUnitDeleterRepositoryUseCase
}

// OrgUnitDeleterUseCase defines the delete use case
type OrgUnitDeleterUseCase interface {
	// DeleteOrgUnitByID deletes a OrgUnit by ID
	DeleteOrgUnitByID(ctx context.Context, orgID uuid.UUID, id string, executorID uuid.UUID) error
}

// NewOrgUnitDeleter returns a new OrgUnitDeleter
func NewOrgUnitDeleter(cfg config.Config, repo repository.OrgUnitDeleterRepositoryUseCase) *OrgUnitDeleter {
	return &OrgUnitDeleter{cfg: cfg, repo: repo}
}

// DeleteOrgUnitByID deletes a OrgUnit by ID
func (svc *OrgUnitDeleter) DeleteOrgUnitByID(ctx context.Context, _ uuid.UUID, id string, executorID uuid.UUID) error {
	if err := svc.repo.Delete(ctx, uuid.MustParse(id), executorID); err != nil {
		return errors.Wrap(err, errors.ErrInternal)
	}
	return nil
}
