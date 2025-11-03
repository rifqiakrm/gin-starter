package auth

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"gin-starter/app"
	"gin-starter/common/interfaces"
	"gin-starter/config"
	cronjobHandler "gin-starter/modules/auth/v1/cronjob/handler"
	"gin-starter/modules/auth/v1/repository"
	"gin-starter/modules/auth/v1/service"
)

// BuildUserHandler builds auth handler
// starting from handler down to repository or tool.
func BuildUserHandler(cfg config.Config, router *gin.Engine, db *gorm.DB, cache interfaces.Cacheable, cloudStorage interfaces.CloudStorageUseCase) {
	// User Repository
	userFinderRepo := repository.NewUserFinderRepository(db, cache)
	userCreatorRepo := repository.NewUserCreatorRepository(db, cache)
	userUpdaterRepo := repository.NewUserUpdaterRepository(db, cache)
	userDeleterRepo := repository.NewUserDeleterRepository(db, cache)
	userRoleCreatorRepo := repository.NewUserRoleCreatorRepository(db, cache)
	userPermissionCreatorRepo := repository.NewUserPermissionCreatorRepository(db, cache)

	// User Service
	userCreatorSvc := service.NewUserCreator(cfg, userCreatorRepo, userFinderRepo, userUpdaterRepo, userRoleCreatorRepo, userPermissionCreatorRepo, cloudStorage)
	userFinderSvc := service.NewUserFinder(cfg, userFinderRepo, cloudStorage)
	userUpdaterSvc := service.NewUserUpdater(cfg, userFinderRepo, userUpdaterRepo, cloudStorage)
	userDeleterSvc := service.NewUserDeleter(cfg, userDeleterRepo)

	// OrgUnit Repository
	orgUnitFinderRepo := repository.NewOrgUnitFinderRepository(db, cache)
	orgUnitCreatorRepo := repository.NewOrgUnitCreatorRepository(db, cache)
	orgUnitUpdaterRepo := repository.NewOrgUnitUpdaterRepository(db, cache)
	orgUnitDeleterRepo := repository.NewOrgUnitDeleterRepository(db, cache)

	// OrgUnit Service
	orgUnitCreatorSvc := service.NewOrgUnitCreator(cfg, orgUnitCreatorRepo, orgUnitFinderRepo, orgUnitUpdaterRepo)
	orgUnitFinderSvc := service.NewOrgUnitFinder(cfg, orgUnitFinderRepo, cloudStorage)
	orgUnitUpdaterSvc := service.NewOrgUnitUpdater(cfg, orgUnitFinderRepo, orgUnitUpdaterRepo)
	orgUnitDeleterSvc := service.NewOrgUnitDeleter(cfg, orgUnitDeleterRepo)

	// Role Repository
	roleFinderRepo := repository.NewRoleFinderRepository(db, cache)
	roleCreatorRepo := repository.NewRoleCreatorRepository(db, cache)
	roleUpdaterRepo := repository.NewRoleUpdaterRepository(db, cache)
	roleDeleterRepo := repository.NewRoleDeleterRepository(db, cache)

	// Role Service
	roleCreatorSvc := service.NewRoleCreator(cfg, roleCreatorRepo, roleFinderRepo, roleUpdaterRepo)
	roleFinderSvc := service.NewRoleFinder(cfg, roleFinderRepo, cloudStorage)
	roleUpdaterSvc := service.NewRoleUpdater(cfg, roleFinderRepo, roleCreatorRepo)
	roleDeleterSvc := service.NewRoleDeleter(cfg, roleDeleterRepo)

	// Permission Repository
	permissionFinderRepo := repository.NewPermissionFinderRepository(db, cache)
	permissionCreatorRepo := repository.NewPermissionCreatorRepository(db, cache)
	permissionUpdaterRepo := repository.NewPermissionUpdaterRepository(db, cache)
	permissionDeleterRepo := repository.NewPermissionDeleterRepository(db, cache)

	// Permission Service
	permissionCreatorSvc := service.NewPermissionCreator(cfg, permissionCreatorRepo, permissionFinderRepo, permissionUpdaterRepo)
	permissionFinderSvc := service.NewPermissionFinder(cfg, permissionFinderRepo, cloudStorage)
	permissionUpdaterSvc := service.NewPermissionUpdater(cfg, permissionFinderRepo, permissionUpdaterRepo)
	permissionDeleterSvc := service.NewPermissionDeleter(cfg, permissionDeleterRepo)

	// Organization Repository
	organizationFinderRepo := repository.NewOrganizationFinderRepository(db, cache)
	organizationCreatorRepo := repository.NewOrganizationCreatorRepository(db, cache)
	organizationUpdaterRepo := repository.NewOrganizationUpdaterRepository(db, cache)
	organizationDeleterRepo := repository.NewOrganizationDeleterRepository(db, cache)

	// Organization Service
	organizationCreatorSvc := service.NewOrganizationCreator(cfg, organizationCreatorRepo, organizationFinderRepo, organizationUpdaterRepo)
	organizationFinderSvc := service.NewOrganizationFinder(cfg, organizationFinderRepo, cloudStorage)
	organizationUpdaterSvc := service.NewOrganizationUpdater(cfg, organizationFinderRepo, organizationUpdaterRepo)
	organizationDeleterSvc := service.NewOrganizationDeleter(cfg, organizationDeleterRepo)

	authService := service.NewAuthService(cfg, userFinderRepo, permissionFinderRepo, orgUnitFinderRepo, organizationFinderRepo, cache)

	// Auth Handler
	authHandler := app.NewAuthHTTPHandler(
		cfg,
		router,
		// User
		authService, userCreatorSvc, userFinderSvc, userUpdaterSvc, userDeleterSvc,
		// OrgUnit
		orgUnitCreatorSvc, orgUnitFinderSvc, orgUnitUpdaterSvc, orgUnitDeleterSvc,
		// Roles
		roleCreatorSvc, roleFinderSvc, roleUpdaterSvc, roleDeleterSvc,
		// Permissions
		permissionCreatorSvc, permissionFinderSvc, permissionUpdaterSvc, permissionDeleterSvc,
		// Organization
		organizationCreatorSvc, organizationFinderSvc, organizationUpdaterSvc, organizationDeleterSvc,
		// Cloud Storage
		cloudStorage,
		// Cache
		cache,
	)

	// User Handler
	authHandler.UserAuthHTTPHandler()
	authHandler.UserFinderHTTPHandler()
	authHandler.UserCreatorHTTPHandler()
	authHandler.UserUpdaterHTTPHandler()
	authHandler.UserDeleterHTTPHandler()
}

// BuildExampleCronjobHandler is used to build the cron handler.
func BuildExampleCronjobHandler(cfg config.Config, db *gorm.DB, cache interfaces.Cacheable, cloudStorage interfaces.CloudStorageUseCase) *cronjobHandler.ExampleCronjob {
	// Repository
	urf := repository.NewUserFinderRepository(db, cache)

	// Service
	svc := service.NewUserFinder(cfg, urf, cloudStorage)

	return cronjobHandler.NewExampleCronjobHandler(svc)
}
