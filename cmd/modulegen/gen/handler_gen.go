package gen

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

type HandlerData struct {
	Schema          string
	Version         string
	EntityCamelCase string
	EntityLower     string
	EntityUpper     string
}

var handlerTemplates = map[string]string{
	"creator": `package handler

import (
	"gin-starter/common/errors"
	"gin-starter/common/interfaces"
	"gin-starter/common/response"
	"gin-starter/middleware"
	"gin-starter/modules/{{.Schema}}/resource"
	"gin-starter/modules/{{.Schema}}/{{.Version}}/service"
	"net/http"
	"github.com/gin-gonic/gin"
)

// {{.EntityUpper}}CreatorHandler handles HTTP requests for creating {{.EntityCamelCase}}.
type {{.EntityUpper}}CreatorHandler struct {
	{{.EntityCamelCase}}UseCase service.{{.EntityUpper}}CreatorUseCase
	cloudStorage interfaces.CloudStorageUseCase
}

// New{{.EntityUpper}}CreatorHandler creates a new {{.EntityUpper}}CreatorHandler.
func New{{.EntityUpper}}CreatorHandler({{.EntityCamelCase}}UseCase service.{{.EntityUpper}}CreatorUseCase, cloudStorage interfaces.CloudStorageUseCase) *{{.EntityUpper}}CreatorHandler {
	return &{{.EntityUpper}}CreatorHandler{
		{{.EntityCamelCase}}UseCase: {{.EntityCamelCase}}UseCase,
		cloudStorage: cloudStorage,
	}
}

// Create{{.EntityUpper}} handles the HTTP request to create a new {{.EntityCamelCase}}.
func (h *{{.EntityUpper}}CreatorHandler) Create{{.EntityUpper}}(c *gin.Context) {
	var req resource.Create{{.EntityUpper}}Request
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

	res, err := h.{{.EntityCamelCase}}UseCase.Create{{.EntityUpper}}(c, orgUnitID, req, userID)
	if err != nil {
		errors.HandleAppError(c, err)
		c.Abort()
		return
	}

	c.JSON(http.StatusCreated, response.SuccessAPIResponse(http.StatusCreated, "success", resource.New{{.EntityUpper}}Resource(res)))
}
`,

	"finder": `package handler

import (
	"gin-starter/common/errors"
	"gin-starter/common/response"
	"gin-starter/middleware"
	"gin-starter/modules/{{.Schema}}/resource"
	"gin-starter/modules/{{.Schema}}/{{.Version}}/service"
	commonResource "gin-starter/resource"
	"net/http"
	"github.com/gin-gonic/gin"
)

// {{.EntityUpper}}FinderHandler handles HTTP requests for retrieving {{.EntityCamelCase}}.
type {{.EntityUpper}}FinderHandler struct {
	{{.EntityCamelCase}}UseCase service.{{.EntityUpper}}FinderUseCase
}

// New{{.EntityUpper}}FinderHandler creates a new {{.EntityUpper}}FinderHandler.
func New{{.EntityUpper}}FinderHandler({{.EntityCamelCase}}UseCase service.{{.EntityUpper}}FinderUseCase) *{{.EntityUpper}}FinderHandler {
	return &{{.EntityUpper}}FinderHandler{
		{{.EntityCamelCase}}UseCase: {{.EntityCamelCase}}UseCase,
	}
}

// Get{{.EntityUpper}}ByID handles the HTTP request to retrieve a {{.EntityCamelCase}} by ID.
func (h *{{.EntityUpper}}FinderHandler) Get{{.EntityUpper}}ByID(c *gin.Context) {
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
	
	res, err := h.{{.EntityCamelCase}}UseCase.Get{{.EntityUpper}}ByID(c, orgUnitID, id, userID)
	if err != nil {
		errors.HandleAppError(c, err)	
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", resource.New{{.EntityUpper}}Resource(res)))
}

// GetAll{{.EntityUpper}}s handles the HTTP request to retrieve all {{.EntityLower}} records.
func (h *{{.EntityUpper}}FinderHandler) GetAll{{.EntityUpper}}s(c *gin.Context) {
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

	orgUnitID, ok := middleware.GetOrgUnitID(c)

	if !ok {
		c.JSON(http.StatusUnauthorized, errors.Wrap(nil, errors.ErrUnauthorized).Response())
		c.Abort()
		return
	}

	list, meta, err := h.{{.EntityCamelCase}}UseCase.GetAll{{.EntityUpper}}s(c, orgUnitID, params.Limit, params.Offset, userID)
	if err != nil {
		errors.HandleAppError(c, err)	
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(
		http.StatusOK,
		"success",
		commonResource.NewList(list, resource.New{{.EntityUpper}}Resource, meta),
	))
}
`,

	"updater": `package handler

import (
	"gin-starter/common/errors"
	"gin-starter/common/interfaces"
	"gin-starter/common/response"
	"gin-starter/middleware"
	"gin-starter/modules/{{.Schema}}/resource"
	"gin-starter/modules/{{.Schema}}/{{.Version}}/service"
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// {{.EntityUpper}}UpdaterHandler handles HTTP requests for updating {{.EntityCamelCase}}.
type {{.EntityUpper}}UpdaterHandler struct {
	{{.EntityCamelCase}}UseCase service.{{.EntityUpper}}UpdaterUseCase
	cloudStorage interfaces.CloudStorageUseCase
}

// New{{.EntityUpper}}UpdaterHandler creates a new {{.EntityUpper}}UpdaterHandler.
func New{{.EntityUpper}}UpdaterHandler({{.EntityCamelCase}}UseCase service.{{.EntityUpper}}UpdaterUseCase, cloudStorage interfaces.CloudStorageUseCase) *{{.EntityUpper}}UpdaterHandler {
	return &{{.EntityUpper}}UpdaterHandler{
		{{.EntityCamelCase}}UseCase: {{.EntityCamelCase}}UseCase,
		cloudStorage: cloudStorage,
	}
}

// Update{{.EntityUpper}} handles the HTTP request to update an existing {{.EntityCamelCase}}.
func (h *{{.EntityUpper}}UpdaterHandler) Update{{.EntityUpper}}(c *gin.Context) {
	var req resource.Update{{.EntityUpper}}Request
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

	res, err := h.{{.EntityCamelCase}}UseCase.Update{{.EntityUpper}}(c, orgUnitID, id, req, userID)
	if err != nil {
		errors.HandleAppError(c, err)	
		c.Abort()
		return
	}

	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", resource.New{{.EntityUpper}}Resource(res)))
}
`,

	"deleter": `package handler

import (
	"gin-starter/common/errors"
	"gin-starter/common/response"
	"gin-starter/middleware"
	"gin-starter/modules/{{.Schema}}/{{.Version}}/service"
	"net/http"
	"github.com/gin-gonic/gin"
)

// {{.EntityUpper}}DeleterHandler handles HTTP requests for deleting {{.EntityCamelCase}}.
type {{.EntityUpper}}DeleterHandler struct {
	{{.EntityCamelCase}}UseCase service.{{.EntityUpper}}DeleterUseCase
}

// New{{.EntityUpper}}DeleterHandler creates a new {{.EntityUpper}}DeleterHandler.
func New{{.EntityUpper}}DeleterHandler({{.EntityCamelCase}}UseCase service.{{.EntityUpper}}DeleterUseCase) *{{.EntityUpper}}DeleterHandler {
	return &{{.EntityUpper}}DeleterHandler{
		{{.EntityCamelCase}}UseCase: {{.EntityCamelCase}}UseCase,
	}
}

// Delete{{.EntityUpper}}ByID handles the HTTP request to delete a {{.EntityCamelCase}} by ID.
func (h *{{.EntityUpper}}DeleterHandler) Delete{{.EntityUpper}}ByID(c *gin.Context) {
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

	if err := h.{{.EntityCamelCase}}UseCase.Delete{{.EntityUpper}}ByID(c, orgUnitID, id, userID); err != nil {
		errors.HandleAppError(c, err)	
		c.Abort()
		return
	}
	c.JSON(http.StatusOK, response.SuccessAPIResponse(http.StatusOK, "success", nil))
}
`,
}

// GenerateHandlers creates handler code files (creator, finder, updater, deleter)
// for the given schema, version, and entity name. The entity name is automatically
// normalized to singular form for cleaner naming conventions.
func GenerateHandlers(schema, version, entity string) error {
	// Normalize entity to singular
	singular := singularize(entity)
	lower := strings.ToLower(singular)
	upper := toPascalCase(singular)
	camel := toCamelCase(singular)

	data := HandlerData{
		Schema:          schema,
		Version:         version,
		EntityCamelCase: camel,
		EntityLower:     strings.ToLower(lower),
		EntityUpper:     strings.Title(upper),
	}

	dir := filepath.Join("modules", schema, version, "handler")
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}

	for action, tmpl := range handlerTemplates {
		t, err := template.New(action).Parse(tmpl)
		if err != nil {
			return err
		}
		var buf bytes.Buffer
		if err := t.Execute(&buf, data); err != nil {
			return err
		}

		filename := filepath.Join(dir, fmt.Sprintf("%s_%s.handler.go", data.EntityLower, action))
		if err := os.WriteFile(filename, buf.Bytes(), 0644); err != nil {
			return err
		}
		fmt.Println("✅ Generated:", filename)
	}
	return nil
}
