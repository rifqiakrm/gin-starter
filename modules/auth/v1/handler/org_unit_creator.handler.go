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

// OrgUnitCreatorHandler handles HTTP requests for creating orgUnit.
type OrgUnitCreatorHandler struct {
	orgUnitUseCase service.OrgUnitCreatorUseCase
	cloudStorage   interfaces.CloudStorageUseCase
}

// NewOrgUnitCreatorHandler creates a new OrgUnitCreatorHandler.
func NewOrgUnitCreatorHandler(orgUnitUseCase service.OrgUnitCreatorUseCase, cloudStorage interfaces.CloudStorageUseCase) *OrgUnitCreatorHandler {
	return &OrgUnitCreatorHandler{
		orgUnitUseCase: orgUnitUseCase,
		cloudStorage:   cloudStorage,
	}
}

// CreateOrgUnit handles the HTTP request to create a new orgUnit.
func (h *OrgUnitCreatorHandler) CreateOrgUnit(c *gin.Context) {
	var req resource.CreateOrgUnitRequest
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

	orgID, ok := middleware.GetOrgID(c)

	if !ok {
		c.JSON(http.StatusUnauthorized, errors.Wrap(nil, errors.ErrUnauthorized).Response())
		c.Abort()
		return
	}

	res, err := h.orgUnitUseCase.CreateOrgUnit(c, orgID, req, userID)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.SuccessAPIResponse(http.StatusCreated, "success", resource.NewOrgUnitResource(res)))
}
