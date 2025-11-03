package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-starter/common/errors"
	"gin-starter/common/interfaces"
	"gin-starter/common/response"
	"gin-starter/middleware"
	"gin-starter/modules/auth/resource"
	"gin-starter/modules/auth/v1/service"
)

// RoleCreatorHandler handles HTTP requests for creating role.
type RoleCreatorHandler struct {
	roleUseCase  service.RoleCreatorUseCase
	cloudStorage interfaces.CloudStorageUseCase
}

// NewRoleCreatorHandler creates a new RoleCreatorHandler.
func NewRoleCreatorHandler(roleUseCase service.RoleCreatorUseCase, cloudStorage interfaces.CloudStorageUseCase) *RoleCreatorHandler {
	return &RoleCreatorHandler{
		roleUseCase:  roleUseCase,
		cloudStorage: cloudStorage,
	}
}

// CreateRole handles the HTTP request to create a new role.
func (h *RoleCreatorHandler) CreateRole(c *gin.Context) {
	var req resource.CreateRoleRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, errors.Wrap(err, errors.ErrInvalidArgument).Response())
		c.Abort()
		return
	}

	userID, ok := middleware.GetUserID(c)

	if !ok {
		c.JSON(http.StatusUnauthorized, errors.Wrap(nil, errors.ErrUnauthorized).Response())
		c.Abort()
		return
	}

	orgUnitID, ok := middleware.GetOrgUnitID(c)

	if !ok {
		c.JSON(http.StatusUnauthorized, errors.Wrap(nil, errors.ErrUnauthorized).Response())
		c.Abort()
		return
	}

	res, err := h.roleUseCase.CreateRole(c, orgUnitID, req, userID)
	if err != nil {
		errors.HandleAppError(c, err)

		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.SuccessAPIResponse(http.StatusCreated, "success", resource.NewRoleResource(res)))
}
