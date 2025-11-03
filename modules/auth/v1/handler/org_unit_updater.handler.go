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

// OrgUnitUpdaterHandler handles HTTP requests for updating orgUnit.
type OrgUnitUpdaterHandler struct {
	orgUnitUseCase service.OrgUnitUpdaterUseCase
	cloudStorage   interfaces.CloudStorageUseCase
}

// NewOrgUnitUpdaterHandler creates a new OrgUnitUpdaterHandler.
func NewOrgUnitUpdaterHandler(orgUnitUseCase service.OrgUnitUpdaterUseCase, cloudStorage interfaces.CloudStorageUseCase) *OrgUnitUpdaterHandler {
	return &OrgUnitUpdaterHandler{
		orgUnitUseCase: orgUnitUseCase,
		cloudStorage:   cloudStorage,
	}
}

// UpdateOrgUnit handles the HTTP request to update an existing orgUnit.
func (h *OrgUnitUpdaterHandler) UpdateOrgUnit(c *gin.Context) {
	var req resource.UpdateOrgUnitRequest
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

	res, err := h.orgUnitUseCase.UpdateOrgUnit(c, id, req, userID)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", resource.NewOrgUnitResource(res)))
}
