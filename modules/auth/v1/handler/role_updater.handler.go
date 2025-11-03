package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"gin-starter/common/errors"
	"gin-starter/common/interfaces"
	"gin-starter/common/response"
	"gin-starter/middleware"
	"gin-starter/modules/auth/resource"
	"gin-starter/modules/auth/v1/service"
)

// RoleUpdaterHandler handles HTTP requests for updating role.
type RoleUpdaterHandler struct {
	roleUseCase  service.RoleUpdaterUseCase
	cloudStorage interfaces.CloudStorageUseCase
}

// NewRoleUpdaterHandler creates a new RoleUpdaterHandler.
func NewRoleUpdaterHandler(roleUseCase service.RoleUpdaterUseCase, cloudStorage interfaces.CloudStorageUseCase) *RoleUpdaterHandler {
	return &RoleUpdaterHandler{
		roleUseCase:  roleUseCase,
		cloudStorage: cloudStorage,
	}
}

// UpdateRole handles the HTTP request to update an existing role.
func (h *RoleUpdaterHandler) UpdateRole(c *gin.Context) {
	var req resource.UpdateRoleRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, errors.Wrap(err, errors.ErrInvalidArgument).Response())
		c.Abort()
		return
	}

	id, err := uuid.Parse(c.Param("id"))

	if err != nil {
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

	res, err := h.roleUseCase.UpdateRole(c, orgUnitID, id, req, userID)
	if err != nil {
		errors.HandleAppError(c, err)

		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", resource.NewRoleResource(res)))
}
