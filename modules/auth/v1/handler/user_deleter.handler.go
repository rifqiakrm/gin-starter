package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-starter/common/errors"
	"gin-starter/common/response"
	"gin-starter/middleware"
	"gin-starter/modules/auth/v1/service"
)

// UserDeleterHandler handles HTTP requests for deleting user.
type UserDeleterHandler struct {
	userUseCase service.UserDeleterUseCase
}

// NewUserDeleterHandler creates a new UserDeleterHandler.
func NewUserDeleterHandler(userUseCase service.UserDeleterUseCase) *UserDeleterHandler {
	return &UserDeleterHandler{
		userUseCase: userUseCase,
	}
}

// DeleteUserByID handles the HTTP request to delete a user by ID.
func (h *UserDeleterHandler) DeleteUserByID(c *gin.Context) {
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

	if err := h.userUseCase.DeleteUserByID(c, orgUnitID, id, userID); err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", nil))
}
