package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-starter/common/errors"
	"gin-starter/common/interfaces"
	"gin-starter/common/response"
	"gin-starter/middleware"
	resource "gin-starter/modules/auth/resource"
	"gin-starter/modules/auth/v1/service"
	commonResource "gin-starter/resource"
)

// PermissionCreatorHandler handles HTTP requests for creating permission.
type PermissionCreatorHandler struct {
	permissionUseCase service.PermissionCreatorUseCase
	cloudStorage      interfaces.CloudStorageUseCase
}

// NewPermissionCreatorHandler creates a new PermissionCreatorHandler.
func NewPermissionCreatorHandler(permissionUseCase service.PermissionCreatorUseCase, cloudStorage interfaces.CloudStorageUseCase) *PermissionCreatorHandler {
	return &PermissionCreatorHandler{
		permissionUseCase: permissionUseCase,
		cloudStorage:      cloudStorage,
	}
}

// CreatePermission handles the HTTP request to create a new permission.
func (h *PermissionCreatorHandler) CreatePermission(c *gin.Context) {
	var req resource.CreatePermissionRequest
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

	res, err := h.permissionUseCase.CreatePermission(c, req, userID)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.SuccessAPIResponse(http.StatusCreated, "success", commonResource.NewList(res, resource.NewPermissionResource, &commonResource.Meta{})))
}
