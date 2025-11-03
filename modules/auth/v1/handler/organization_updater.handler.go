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

// OrganizationUpdaterHandler handles HTTP requests for updating organization.
type OrganizationUpdaterHandler struct {
	organizationUseCase service.OrganizationUpdaterUseCase
	cloudStorage        interfaces.CloudStorageUseCase
}

// NewOrganizationUpdaterHandler creates a new OrganizationUpdaterHandler.
func NewOrganizationUpdaterHandler(organizationUseCase service.OrganizationUpdaterUseCase, cloudStorage interfaces.CloudStorageUseCase) *OrganizationUpdaterHandler {
	return &OrganizationUpdaterHandler{
		organizationUseCase: organizationUseCase,
		cloudStorage:        cloudStorage,
	}
}

// UpdateOrganization handles the HTTP request to update an existing organization.
func (h *OrganizationUpdaterHandler) UpdateOrganization(c *gin.Context) {
	var req resource.UpdateOrganizationRequest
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

	res, err := h.organizationUseCase.UpdateOrganization(c, id, req, userID)
	if err != nil {
		errors.HandleAppError(c, err)

		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", resource.NewOrganizationResource(res)))
}
