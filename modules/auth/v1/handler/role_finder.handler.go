package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-starter/common/errors"
	"gin-starter/common/response"
	"gin-starter/middleware"
	"gin-starter/modules/auth/resource"
	"gin-starter/modules/auth/v1/service"
	commonResource "gin-starter/resource"
)

// RoleFinderHandler handles HTTP requests for retrieving role.
type RoleFinderHandler struct {
	roleUseCase service.RoleFinderUseCase
}

// NewRoleFinderHandler creates a new RoleFinderHandler.
func NewRoleFinderHandler(roleUseCase service.RoleFinderUseCase) *RoleFinderHandler {
	return &RoleFinderHandler{
		roleUseCase: roleUseCase,
	}
}

// GetRoleByID handles the HTTP request to retrieve a role by ID.
func (h *RoleFinderHandler) GetRoleByID(c *gin.Context) {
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

	res, err := h.roleUseCase.GetRoleByID(c, orgUnitID, id, userID)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", resource.NewRoleResource(res)))
}

// GetAllRoles handles the HTTP request to retrieve all role records.
func (h *RoleFinderHandler) GetAllRoles(c *gin.Context) {
	var params commonResource.PaginationQueryParam
	if err := c.ShouldBindQuery(&params); err != nil {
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

	list, meta, err := h.roleUseCase.GetAllRoles(c, orgUnitID, params.Limit, params.Offset, userID)
	if err != nil {
		errors.HandleAppError(c, err)

		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(
		http.StatusOK,
		"success",
		commonResource.NewList(list, resource.NewRoleResource, meta),
	))
}
