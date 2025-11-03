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

// OrganizationCreatorHandler handles HTTP requests for creating organization.
type OrganizationCreatorHandler struct {
	organizationUseCase service.OrganizationCreatorUseCase
	cloudStorage        interfaces.CloudStorageUseCase
}

// NewOrganizationCreatorHandler creates a new OrganizationCreatorHandler.
func NewOrganizationCreatorHandler(organizationUseCase service.OrganizationCreatorUseCase, cloudStorage interfaces.CloudStorageUseCase) *OrganizationCreatorHandler {
	return &OrganizationCreatorHandler{
		organizationUseCase: organizationUseCase,
		cloudStorage:        cloudStorage,
	}
}

// CreateOrganization handles the HTTP request to create a new organization.
func (h *OrganizationCreatorHandler) CreateOrganization(c *gin.Context) {
	var req resource.CreateOrganizationRequest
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

	res, err := h.organizationUseCase.CreateOrganization(c, req, userID)
	if err != nil {
		errors.HandleAppError(c, err)

		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.SuccessAPIResponse(http.StatusCreated, "success", resource.NewOrganizationResource(res)))
}
