// Package service provides service
package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	commonCache "gin-starter/common/cache"
	"gin-starter/common/errors"
	"gin-starter/common/helper"
	"gin-starter/common/interfaces"
	"gin-starter/config"
	"gin-starter/modules/auth/entity"
	"gin-starter/modules/auth/v1/repository"
)

// AuthService is a service for auth
type AuthService struct {
	cfg                    config.Config
	userFinderRepo         repository.UserFinderRepositoryUseCase
	permissionFinderRepo   repository.PermissionFinderRepositoryUseCase
	orgUnitFinderRepo      repository.OrgUnitFinderRepositoryUseCase
	organizationFinderRepo repository.OrganizationFinderRepositoryUseCase
	cache                  interfaces.Cacheable
}

// AuthUseCase is a use case for auth
type AuthUseCase interface {
	// AuthValidate is a function that validates the auth
	AuthValidate(ctx context.Context, email, password string) (*entity.User, error)
	// GenerateAccessToken is a function that generates an access token
	GenerateAccessToken(ctx context.Context, user *entity.User) (*entity.Token, error)
	// GenerateRefreshToken generates a long-lived refresh token.
	GenerateRefreshToken(ctx context.Context, user *entity.User) (*entity.Token, error)
	// RefreshAccessToken validates the refresh token and issues a new access token.
	RefreshAccessToken(ctx context.Context, refreshToken string) (*entity.Token, error)
}

// NewAuthService is a constructor for AuthService
func NewAuthService(
	cfg config.Config,
	userFinderRepo repository.UserFinderRepositoryUseCase,
	permissionFinderRepo repository.PermissionFinderRepositoryUseCase,
	orgUnitFinderRepo repository.OrgUnitFinderRepositoryUseCase,
	organizationFinderRepo repository.OrganizationFinderRepositoryUseCase,
	cache interfaces.Cacheable,
) *AuthService {
	return &AuthService{
		cfg:                    cfg,
		userFinderRepo:         userFinderRepo,
		permissionFinderRepo:   permissionFinderRepo,
		orgUnitFinderRepo:      orgUnitFinderRepo,
		organizationFinderRepo: organizationFinderRepo,
		cache:                  cache,
	}
}

// AuthValidate is a function that validates the auth
func (svc *AuthService) AuthValidate(ctx context.Context, email, password string) (*entity.User, error) {
	user, err := svc.userFinderRepo.FindByEmailOnly(ctx, email, false)

	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))

	if err != nil {
		return nil, errors.ErrInvalidCredentials
	}

	_, err = svc.permissionFinderRepo.FindAllPermissionsByUserID(ctx, user.ID)

	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	// find cache
	res, _ := svc.cache.Get(fmt.Sprintf(commonCache.UserOrgIDByUserID, user.ID.String()))

	if res == nil {
		orgUnit, err := svc.orgUnitFinderRepo.FindByID(ctx, user.OrgUnitID, false)

		if err != nil {
			return nil, errors.Wrap(err, errors.ErrInternal)
		}

		organization, err := svc.organizationFinderRepo.FindByID(ctx, orgUnit.OrgID, false)

		if err != nil {
			return nil, errors.Wrap(err, errors.ErrInternal)
		}

		_ = svc.cache.Set(fmt.Sprintf(commonCache.UserOrgIDByUserID, user.ID.String()), organization.ID.String(), commonCache.OneMonth)
	}

	return user, nil
}

// GenerateAccessToken is a function that generates an access token
func (svc *AuthService) GenerateAccessToken(_ context.Context, user *entity.User) (*entity.Token, error) {
	token, err := helper.JWTEncodeAccess(svc.cfg, user.ID.String(), svc.cfg.JWTConfig.Issuer)

	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return &entity.Token{
		Token: token,
	}, nil
}

// GenerateRefreshToken generates a long-lived refresh token for a user.
func (svc *AuthService) GenerateRefreshToken(_ context.Context, user *entity.User) (*entity.Token, error) {
	token, err := helper.JWTEncodeRefresh(svc.cfg, user.ID.String(), svc.cfg.JWTConfig.Issuer)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}
	return &entity.Token{Token: token}, nil
}

// RefreshAccessToken validates the refresh token and issues a new access token.
func (svc *AuthService) RefreshAccessToken(ctx context.Context, refreshToken string) (*entity.Token, error) {
	claims, err := helper.JWTDecode(svc.cfg, refreshToken)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	// find user
	user, err := svc.userFinderRepo.FindByID(ctx, uuid.Nil, uuid.MustParse(claims.Subject), false)

	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	if user == nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	_, err = svc.permissionFinderRepo.FindAllPermissionsByUserID(ctx, user.ID)

	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	// issue new access token from refresh claims
	token, err := helper.JWTEncodeAccess(svc.cfg, claims.Subject, claims.Issuer)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return &entity.Token{Token: token}, nil
}
