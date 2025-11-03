package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-starter/common/errors"
	"gin-starter/common/response"
	"gin-starter/middleware"
	"gin-starter/modules/auth/v1/service"
)

// RoleDeleterHandler handles HTTP requests for deleting role.
type RoleDeleterHandler struct {
	roleUseCase service.RoleDeleterUseCase
}

// NewRoleDeleterHandler creates a new RoleDeleterHandler.
func NewRoleDeleterHandler(roleUseCase service.RoleDeleterUseCase) *RoleDeleterHandler {
	return &RoleDeleterHandler{
		roleUseCase: roleUseCase,
	}
}

// DeleteRoleByID handles the HTTP request to delete a role by ID.
func (h *RoleDeleterHandler) DeleteRoleByID(c *gin.Context) {
	id := c.Param("id")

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

	if err := h.roleUseCase.DeleteRoleByID(c, orgUnitID, id, userID); err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", nil))
}
