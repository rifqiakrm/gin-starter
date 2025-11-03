package app

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-starter/common/constant"
	"gin-starter/common/errors"
	"gin-starter/common/interfaces"
	"gin-starter/config"
	"gin-starter/middleware"
	authhandlerv1 "gin-starter/modules/auth/v1/handler"
	authservicev1 "gin-starter/modules/auth/v1/service"
)

// DeprecatedAPI is a handler for deprecated APIs
func DeprecatedAPI(c *gin.Context) {
	c.JSON(http.StatusForbidden, errors.Wrap(nil, errors.ErrAPIDeprecated).Response())
	c.Abort()
}

// DefaultHTTPHandler is a handler for default APIs
func DefaultHTTPHandler(_ config.Config, router *gin.Engine) {
	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, errors.Wrap(nil, errors.ErrInvalidRoute).Response())
		c.Abort()
	})
}

// AuthHTTPHandler is a struct to handle dependencies injection
type AuthHTTPHandler struct {
	cfg         config.Config
	router      *gin.Engine
	userAuth    authservicev1.AuthUseCase
	userCreator authservicev1.UserCreatorUseCase
	userFinder  authservicev1.UserFinderUseCase
	userUpdater authservicev1.UserUpdaterUseCase
	userDeleter authservicev1.UserDeleterUseCase

	orgUnitCreator authservicev1.OrgUnitCreatorUseCase
	orgUnitFinder  authservicev1.OrgUnitFinderUseCase
	orgUnitUpdater authservicev1.OrgUnitUpdaterUseCase
	orgUnitDeleter authservicev1.OrgUnitDeleterUseCase

	roleCreator authservicev1.RoleCreatorUseCase
	roleFinder  authservicev1.RoleFinderUseCase
	roleUpdater authservicev1.RoleUpdaterUseCase
	roleDeleter authservicev1.RoleDeleterUseCase

	permCreator authservicev1.PermissionCreatorUseCase
	permFinder  authservicev1.PermissionFinderUseCase
	permUpdater authservicev1.PermissionUpdaterUseCase
	permDeleter authservicev1.PermissionDeleterUseCase

	orgCreator authservicev1.OrganizationCreatorUseCase
	orgFinder  authservicev1.OrganizationFinderUseCase
	orgUpdater authservicev1.OrganizationUpdaterUseCase
	orgDeleter authservicev1.OrganizationDeleterUseCase

	cloudStorage interfaces.CloudStorageUseCase
	cache        interfaces.Cacheable
}

// NewAuthHTTPHandler creates new AuthHTTPHandler
func NewAuthHTTPHandler(
	cfg config.Config,
	router *gin.Engine,
	userAuth authservicev1.AuthUseCase,
	userCreator authservicev1.UserCreatorUseCase,
	userFinder authservicev1.UserFinderUseCase,
	userUpdater authservicev1.UserUpdaterUseCase,
	userDeleter authservicev1.UserDeleterUseCase,

	orgUnitCreator authservicev1.OrgUnitCreatorUseCase,
	orgUnitFinder authservicev1.OrgUnitFinderUseCase,
	orgUnitUpdater authservicev1.OrgUnitUpdaterUseCase,
	orgUnitDeleter authservicev1.OrgUnitDeleterUseCase,

	roleCreator authservicev1.RoleCreatorUseCase,
	roleFinder authservicev1.RoleFinderUseCase,
	roleUpdater authservicev1.RoleUpdaterUseCase,
	roleDeleter authservicev1.RoleDeleterUseCase,

	permCreator authservicev1.PermissionCreatorUseCase,
	permFinder authservicev1.PermissionFinderUseCase,
	permUpdater authservicev1.PermissionUpdaterUseCase,
	permDeleter authservicev1.PermissionDeleterUseCase,

	orgCreator authservicev1.OrganizationCreatorUseCase,
	orgFinder authservicev1.OrganizationFinderUseCase,
	orgUpdater authservicev1.OrganizationUpdaterUseCase,
	orgDeleter authservicev1.OrganizationDeleterUseCase,

	cloudStorage interfaces.CloudStorageUseCase,
	cache interfaces.Cacheable,
) *AuthHTTPHandler {
	return &AuthHTTPHandler{
		cfg:         cfg,
		router:      router,
		userAuth:    userAuth,
		userCreator: userCreator,
		userFinder:  userFinder,
		userUpdater: userUpdater,
		userDeleter: userDeleter,

		orgUnitCreator: orgUnitCreator,
		orgUnitFinder:  orgUnitFinder,
		orgUnitUpdater: orgUnitUpdater,
		orgUnitDeleter: orgUnitDeleter,

		roleCreator: roleCreator,
		roleFinder:  roleFinder,
		roleUpdater: roleUpdater,
		roleDeleter: roleDeleter,

		permCreator: permCreator,
		permFinder:  permFinder,
		permUpdater: permUpdater,
		permDeleter: permDeleter,

		orgCreator: orgCreator,
		orgFinder:  orgFinder,
		orgUpdater: orgUpdater,
		orgDeleter: orgDeleter,

		cloudStorage: cloudStorage,
		cache:        cache,
	}
}

// UserAuthHTTPHandler is a handler for auth APIs
func (h *AuthHTTPHandler) UserAuthHTTPHandler() {
	hnd := authhandlerv1.NewAuthHandler(h.userAuth)
	v1 := h.router.Group("/auth/v1")
	{
		v1.POST("/login", hnd.Login)
		v1.POST("/refresh", hnd.RefreshToken)
	}
}

// UserFinderHTTPHandler is a handler for user finder APIs
func (h *AuthHTTPHandler) UserFinderHTTPHandler() {
	userHnd := authhandlerv1.NewUserFinderHandler(h.userFinder)
	orgUnitHnd := authhandlerv1.NewOrgUnitFinderHandler(h.orgUnitFinder)
	roleHnd := authhandlerv1.NewRoleFinderHandler(h.roleFinder)
	permHnd := authhandlerv1.NewPermissionFinderHandler(h.permFinder)
	orgHnd := authhandlerv1.NewOrganizationFinderHandler(h.orgFinder)

	v1 := h.router.Group("/auth/v1", middleware.Auth(h.cfg, h.cache))
	{
		users := v1.Group("/users", middleware.RequirePermission(
			constant.PermUserView,
			constant.PermPeopleManage,
			constant.PermOrganizationView,
			constant.PermOrganizationManage,
			constant.PermSystemManage,
		))
		{
			users.GET("", userHnd.GetAllUsers)
			users.GET("/:id", userHnd.GetUserByID)
		}

		orgUnits := v1.Group("/org-units", middleware.RequirePermission(
			constant.PermOrganizationView,
			constant.PermOrganizationManage,
			constant.PermSystemManage,
		))
		{
			orgUnits.GET("", orgUnitHnd.GetAllOrgUnits)
			orgUnits.GET("/:id", orgUnitHnd.GetOrgUnitByID)
		}

		roles := v1.Group("/roles", middleware.RequirePermission(
			constant.PermRoleView,
			constant.PermOrganizationView,
			constant.PermOrganizationManage,
			constant.PermSystemManage,
		))
		{
			roles.GET("", roleHnd.GetAllRoles)
			roles.GET("/:id", roleHnd.GetRoleByID)
		}

		perms := v1.Group("/perms", middleware.RequirePermission(
			constant.PermPermissionView,
			constant.PermPermissionManage,
			constant.PermOrganizationManage,
			constant.PermSystemManage,
		))
		{
			perms.GET("", permHnd.GetAllPermissions)
			perms.GET("/:id", permHnd.GetPermissionByID)
		}

		orgs := v1.Group("/orgs", middleware.RequirePermission(
			constant.PermOrganizationView,
			constant.PermOrganizationManage,
			constant.PermSystemManage,
		))
		{
			orgs.GET("", orgHnd.GetAllOrganizations)
			orgs.GET("/:id", orgHnd.GetOrganizationByID)
		}
	}
}

// UserCreatorHTTPHandler is a handler for user creation APIs
func (h *AuthHTTPHandler) UserCreatorHTTPHandler() {
	userHnd := authhandlerv1.NewUserCreatorHandler(h.userCreator, h.cloudStorage)
	orgUnitHnd := authhandlerv1.NewOrgUnitCreatorHandler(h.orgUnitCreator, h.cloudStorage)
	roleHnd := authhandlerv1.NewRoleCreatorHandler(h.roleCreator, h.cloudStorage)
	permHnd := authhandlerv1.NewPermissionCreatorHandler(h.permCreator, h.cloudStorage)
	orgHnd := authhandlerv1.NewOrganizationCreatorHandler(h.orgCreator, h.cloudStorage)

	v1 := h.router.Group("/auth/v1", middleware.Auth(h.cfg, h.cache))
	{
		users := v1.Group("/users", middleware.RequirePermission(
			constant.PermUserView,
			constant.PermPeopleManage,
			constant.PermOrganizationView,
			constant.PermOrganizationManage,
			constant.PermSystemManage,
		))
		{
			users.POST("", userHnd.CreateUser)
		}

		orgUnits := v1.Group("/org-units", middleware.RequirePermission(
			constant.PermOrganizationManage,
			constant.PermSystemManage,
		))
		{
			orgUnits.POST("", orgUnitHnd.CreateOrgUnit)
		}

		roles := v1.Group("/roles", middleware.RequirePermission(
			constant.PermRoleCreate,
			constant.PermSystemManage,
		))
		{
			roles.POST("", roleHnd.CreateRole)
		}

		perms := v1.Group("/perms", middleware.RequirePermission(
			constant.PermPermissionManage,
			constant.PermSystemManage,
		))
		{
			perms.POST("", permHnd.CreatePermission)
		}

		orgs := v1.Group("/orgs", middleware.RequirePermission(
			constant.PermOrganizationManage,
			constant.PermSystemManage,
		))
		{
			orgs.POST("", orgHnd.CreateOrganization)
		}
	}
}

// UserUpdaterHTTPHandler is a handler for user update APIs
func (h *AuthHTTPHandler) UserUpdaterHTTPHandler() {
	userHnd := authhandlerv1.NewUserUpdaterHandler(h.userUpdater, h.cloudStorage)
	orgUnitHnd := authhandlerv1.NewOrgUnitUpdaterHandler(h.orgUnitUpdater, h.cloudStorage)
	roleHnd := authhandlerv1.NewRoleUpdaterHandler(h.roleUpdater, h.cloudStorage)
	permHnd := authhandlerv1.NewPermissionUpdaterHandler(h.permUpdater, h.cloudStorage)
	orgHnd := authhandlerv1.NewOrganizationUpdaterHandler(h.orgUpdater, h.cloudStorage)

	v1 := h.router.Group("/auth/v1", middleware.Auth(h.cfg, h.cache))
	{
		users := v1.Group("/users", middleware.RequirePermission(
			constant.PermUserUpdate,
			constant.PermSystemManage,
		))
		{
			users.PUT("/:id", userHnd.UpdateUser)
		}

		orgUnits := v1.Group("/org-units", middleware.RequirePermission(
			constant.PermOrganizationUpdate,
			constant.PermSystemManage,
		))
		{
			orgUnits.PUT("/:id", orgUnitHnd.UpdateOrgUnit)
		}

		roles := v1.Group("/roles", middleware.RequirePermission(
			constant.PermRoleUpdate,
			constant.PermSystemManage,
		))
		{
			roles.PUT("/:id", roleHnd.UpdateRole)
		}

		perms := v1.Group("/perms", middleware.RequirePermission(
			constant.PermPermissionManage,
			constant.PermSystemManage,
		))
		{
			perms.PUT("/:id", permHnd.UpdatePermission)
		}

		orgs := v1.Group("/orgs", middleware.RequirePermission(
			constant.PermOrganizationUpdate,
			constant.PermSystemManage,
		))
		{
			orgs.PUT("/:id", orgHnd.UpdateOrganization)
		}
	}
}

// UserDeleterHTTPHandler is a handler for user delete APIs
func (h *AuthHTTPHandler) UserDeleterHTTPHandler() {
	userHnd := authhandlerv1.NewUserDeleterHandler(h.userDeleter)
	orgUnitHnd := authhandlerv1.NewOrgUnitDeleterHandler(h.orgUnitDeleter)
	roleHnd := authhandlerv1.NewRoleDeleterHandler(h.roleDeleter)
	permHnd := authhandlerv1.NewPermissionDeleterHandler(h.permDeleter)
	orgHnd := authhandlerv1.NewOrganizationDeleterHandler(h.orgDeleter)

	v1 := h.router.Group("/auth/v1", middleware.Auth(h.cfg, h.cache))
	{
		users := v1.Group("/users", middleware.RequirePermission(
			constant.PermUserDeactivate,
			constant.PermSystemManage,
		))
		{
			users.DELETE("/:id", userHnd.DeleteUserByID)
		}

		orgUnits := v1.Group("/org-units", middleware.RequirePermission(
			constant.PermOrganizationManage,
			constant.PermSystemManage,
		))
		{
			orgUnits.DELETE("/:id", orgUnitHnd.DeleteOrgUnitByID)
		}

		roles := v1.Group("/roles", middleware.RequirePermission(
			constant.PermRoleDelete,
			constant.PermSystemManage,
		))
		{
			roles.DELETE("/:id", roleHnd.DeleteRoleByID)
		}

		perms := v1.Group("/perms", middleware.RequirePermission(
			constant.PermPermissionManage,
			constant.PermSystemManage,
		))
		{
			perms.DELETE("/:id", permHnd.DeletePermissionByID)
		}

		orgs := v1.Group("/orgs", middleware.RequirePermission(
			constant.PermOrganizationManage,
			constant.PermSystemManage,
		))
		{
			orgs.DELETE("/:id", orgHnd.DeleteOrganizationByID)
		}
	}
}
