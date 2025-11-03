package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-starter/common/errors"
	"gin-starter/common/response"
	"gin-starter/middleware"
	"gin-starter/modules/auth/resource"
	"gin-starter/modules/auth/v1/service"
	commonResource "gin-starter/resource"
)

// OrgUnitFinderHandler handles HTTP requests for retrieving orgUnit.
type OrgUnitFinderHandler struct {
	orgUnitUseCase service.OrgUnitFinderUseCase
}

// NewOrgUnitFinderHandler creates a new OrgUnitFinderHandler.
func NewOrgUnitFinderHandler(orgUnitUseCase service.OrgUnitFinderUseCase) *OrgUnitFinderHandler {
	return &OrgUnitFinderHandler{
		orgUnitUseCase: orgUnitUseCase,
	}
}

// GetOrgUnitByID handles the HTTP request to retrieve a orgUnit by ID.
func (h *OrgUnitFinderHandler) GetOrgUnitByID(c *gin.Context) {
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

	res, err := h.orgUnitUseCase.GetOrgUnitByID(c, orgID, id, userID)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", resource.NewOrgUnitResource(res)))
}

// GetAllOrgUnits handles the HTTP request to retrieve all org_unit records.
func (h *OrgUnitFinderHandler) GetAllOrgUnits(c *gin.Context) {
	var params commonResource.PaginationQueryParam
	if err := c.ShouldBindQuery(&params); err != nil {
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

	list, meta, err := h.orgUnitUseCase.GetAllOrgUnits(c, orgID, params.Limit, params.Offset, userID)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(
		http.StatusOK,
		"success",
		commonResource.NewList(list, resource.NewOrgUnitResource, meta),
	))
}
