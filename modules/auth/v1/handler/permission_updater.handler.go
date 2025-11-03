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

// PermissionUpdaterHandler handles HTTP requests for updating permission.
type PermissionUpdaterHandler struct {
	permissionUseCase service.PermissionUpdaterUseCase
	cloudStorage      interfaces.CloudStorageUseCase
}

// NewPermissionUpdaterHandler creates a new PermissionUpdaterHandler.
func NewPermissionUpdaterHandler(permissionUseCase service.PermissionUpdaterUseCase, cloudStorage interfaces.CloudStorageUseCase) *PermissionUpdaterHandler {
	return &PermissionUpdaterHandler{
		permissionUseCase: permissionUseCase,
		cloudStorage:      cloudStorage,
	}
}

// UpdatePermission handles the HTTP request to update an existing permission.
func (h *PermissionUpdaterHandler) UpdatePermission(c *gin.Context) {
	var req resource.UpdatePermissionRequest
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

	res, err := h.permissionUseCase.UpdatePermission(c, id, req, userID)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", resource.NewPermissionResource(res)))
}
