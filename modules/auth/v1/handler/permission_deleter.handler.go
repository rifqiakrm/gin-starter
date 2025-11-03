package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-starter/common/errors"
	"gin-starter/common/response"
	"gin-starter/middleware"
	"gin-starter/modules/auth/v1/service"
)

// PermissionDeleterHandler handles HTTP requests for deleting permission.
type PermissionDeleterHandler struct {
	permissionUseCase service.PermissionDeleterUseCase
}

// NewPermissionDeleterHandler creates a new PermissionDeleterHandler.
func NewPermissionDeleterHandler(permissionUseCase service.PermissionDeleterUseCase) *PermissionDeleterHandler {
	return &PermissionDeleterHandler{
		permissionUseCase: permissionUseCase,
	}
}

// DeletePermissionByID handles the HTTP request to delete a permission by ID.
func (h *PermissionDeleterHandler) DeletePermissionByID(c *gin.Context) {
	id := c.Param("id")

	userID, ok := middleware.GetUserID(c)

	if !ok {
		c.JSON(http.StatusUnauthorized, errors.Wrap(nil, errors.ErrUnauthorized).Response())
		c.Abort()
		return
	}

	if err := h.permissionUseCase.DeletePermissionByID(c, id, userID); err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", nil))
}
