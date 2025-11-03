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

// PermissionFinderHandler handles HTTP requests for retrieving permission.
type PermissionFinderHandler struct {
	permissionUseCase service.PermissionFinderUseCase
}

// NewPermissionFinderHandler creates a new PermissionFinderHandler.
func NewPermissionFinderHandler(permissionUseCase service.PermissionFinderUseCase) *PermissionFinderHandler {
	return &PermissionFinderHandler{
		permissionUseCase: permissionUseCase,
	}
}

// GetPermissionByID handles the HTTP request to retrieve a permission by ID.
func (h *PermissionFinderHandler) GetPermissionByID(c *gin.Context) {
	id := c.Param("id")

	userID, ok := middleware.GetUserID(c)

	if !ok {
		c.JSON(http.StatusUnauthorized, errors.Wrap(nil, errors.ErrUnauthorized).Response())
		c.Abort()
		return
	}

	res, err := h.permissionUseCase.GetPermissionByID(c, id, userID)
	if err != nil {
		errors.HandleAppError(c, err)

		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", resource.NewPermissionResource(res)))
}

// GetAllPermissions handles the HTTP request to retrieve all permission records.
func (h *PermissionFinderHandler) GetAllPermissions(c *gin.Context) {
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

	list, meta, err := h.permissionUseCase.GetAllPermissions(c, params.Limit, params.Offset, userID)
	if err != nil {
		errors.HandleAppError(c, err)

		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(
		http.StatusOK,
		"success",
		commonResource.NewList(list, resource.NewPermissionResource, meta),
	))
}
