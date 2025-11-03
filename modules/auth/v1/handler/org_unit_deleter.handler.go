package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-starter/common/errors"
	"gin-starter/common/response"
	"gin-starter/middleware"
	"gin-starter/modules/auth/v1/service"
)

// OrgUnitDeleterHandler handles HTTP requests for deleting orgUnit.
type OrgUnitDeleterHandler struct {
	orgUnitUseCase service.OrgUnitDeleterUseCase
}

// NewOrgUnitDeleterHandler creates a new OrgUnitDeleterHandler.
func NewOrgUnitDeleterHandler(orgUnitUseCase service.OrgUnitDeleterUseCase) *OrgUnitDeleterHandler {
	return &OrgUnitDeleterHandler{
		orgUnitUseCase: orgUnitUseCase,
	}
}

// DeleteOrgUnitByID handles the HTTP request to delete a orgUnit by ID.
func (h *OrgUnitDeleterHandler) DeleteOrgUnitByID(c *gin.Context) {
	id := c.Param("id")

	userID, ok := middleware.GetUserID(c)

	if !ok {
		c.JSON(http.StatusUnauthorized, errors.Wrap(nil, errors.ErrUnauthorized).Response())
		c.Abort()
		return
	}

	orgID, ok := middleware.GetOrgID(c)

	if !ok {
		c.JSON(http.StatusUnauthorized, errors.Wrap(nil, errors.ErrUnauthorized).Response())
		c.Abort()
		return
	}

	if err := h.orgUnitUseCase.DeleteOrgUnitByID(c, orgID, id, userID); err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", nil))
}
