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

// OrganizationFinderHandler handles HTTP requests for retrieving organization.
type OrganizationFinderHandler struct {
	organizationUseCase service.OrganizationFinderUseCase
}

// NewOrganizationFinderHandler creates a new OrganizationFinderHandler.
func NewOrganizationFinderHandler(organizationUseCase service.OrganizationFinderUseCase) *OrganizationFinderHandler {
	return &OrganizationFinderHandler{
		organizationUseCase: organizationUseCase,
	}
}

// GetOrganizationByID handles the HTTP request to retrieve a organization by ID.
func (h *OrganizationFinderHandler) GetOrganizationByID(c *gin.Context) {
	id := c.Param("id")

	userID, ok := middleware.GetUserID(c)

	if !ok {
		c.JSON(http.StatusUnauthorized, errors.Wrap(nil, errors.ErrUnauthorized).Response())
		c.Abort()
		return
	}

	res, err := h.organizationUseCase.GetOrganizationByID(c, id, userID)
	if err != nil {
		errors.HandleAppError(c, err)

		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", resource.NewOrganizationResource(res)))
}

// GetAllOrganizations handles the HTTP request to retrieve all organization records.
func (h *OrganizationFinderHandler) GetAllOrganizations(c *gin.Context) {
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

	list, meta, err := h.organizationUseCase.GetAllOrganizations(c, params.Limit, params.Offset, userID)
	if err != nil {
		errors.HandleAppError(c, err)

		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(
		http.StatusOK,
		"success",
		commonResource.NewList(list, resource.NewOrganizationResource, meta),
	))
}
