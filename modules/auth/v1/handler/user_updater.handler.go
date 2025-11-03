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

// UserUpdaterHandler handles HTTP requests for updating user.
type UserUpdaterHandler struct {
	userUseCase  service.UserUpdaterUseCase
	cloudStorage interfaces.CloudStorageUseCase
}

// NewUserUpdaterHandler creates a new UserUpdaterHandler.
func NewUserUpdaterHandler(userUseCase service.UserUpdaterUseCase, cloudStorage interfaces.CloudStorageUseCase) *UserUpdaterHandler {
	return &UserUpdaterHandler{
		userUseCase:  userUseCase,
		cloudStorage: cloudStorage,
	}
}

// UpdateUser handles the HTTP request to update an existing user.
func (h *UserUpdaterHandler) UpdateUser(c *gin.Context) {
	var req resource.UpdateUserRequest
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

	res, err := h.userUseCase.UpdateUser(c, orgUnitID, id, req, userID)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", resource.NewUserResource(res)))
}
