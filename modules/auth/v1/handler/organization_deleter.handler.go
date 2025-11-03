package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-starter/common/errors"
	"gin-starter/common/response"
	"gin-starter/middleware"
	"gin-starter/modules/auth/v1/service"
)

// OrganizationDeleterHandler handles HTTP requests for deleting organization.
type OrganizationDeleterHandler struct {
	organizationUseCase service.OrganizationDeleterUseCase
}

// NewOrganizationDeleterHandler creates a new OrganizationDeleterHandler.
func NewOrganizationDeleterHandler(organizationUseCase service.OrganizationDeleterUseCase) *OrganizationDeleterHandler {
	return &OrganizationDeleterHandler{
		organizationUseCase: organizationUseCase,
	}
}

// DeleteOrganizationByID handles the HTTP request to delete a organization by ID.
func (h *OrganizationDeleterHandler) DeleteOrganizationByID(c *gin.Context) {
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

	if err := h.organizationUseCase.DeleteOrganizationByID(c, orgUnitID, id, userID); err != nil {
		errors.HandleAppError(c, err)

		c.Abort()
		return
	}
	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", nil))
}
