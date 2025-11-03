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

// UserCreatorHandler handles HTTP requests for creating user.
type UserCreatorHandler struct {
	userUseCase  service.UserCreatorUseCase
	cloudStorage interfaces.CloudStorageUseCase
}

// NewUserCreatorHandler creates a new UserCreatorHandler.
func NewUserCreatorHandler(userUseCase service.UserCreatorUseCase, cloudStorage interfaces.CloudStorageUseCase) *UserCreatorHandler {
	return &UserCreatorHandler{
		userUseCase:  userUseCase,
		cloudStorage: cloudStorage,
	}
}

// CreateUser handles the HTTP request to create a new user.
func (h *UserCreatorHandler) CreateUser(c *gin.Context) {
	var req resource.CreateUserRequest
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

	res, err := h.userUseCase.CreateUser(c, orgUnitID, req, userID)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.SuccessAPIResponse(http.StatusCreated, "success", resource.NewUserResource(res)))
}
