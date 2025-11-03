package gen

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// ServiceData holds template data for service generation
type ServiceData struct {
	Schema          string
	Version         string
	EntityLower     string
	EntityUpper     string
	EntityCamelCase string
}

// singularize converts plural nouns to singular form with common rules.
// It’s not perfect like inflection libraries, but good enough for DB entities.
func singularize(word string) string {
	word = strings.ToLower(word)

	// Handle common special cases
	irregulars := map[string]string{
		"people":   "person",
		"men":      "man",
		"women":    "woman",
		"children": "child",
		"teeth":    "tooth",
		"feet":     "foot",
		"geese":    "goose",
		"mice":     "mouse",
		"data":     "datum",
		"indices":  "index",
		"matrices": "matrix",
		"vertices": "vertex",
		"statuses": "status",
		"courses":  "course",
		"quizzes":  "quiz",
	}
	if val, ok := irregulars[word]; ok {
		return val
	}

	// Handle endings
	switch {
	case strings.HasSuffix(word, "ies"):
		// companies -> company
		return word[:len(word)-3] + "y"
	case strings.HasSuffix(word, "ves"):
		// wolves -> wolf, knives -> knife
		base := word[:len(word)-3]
		if strings.HasSuffix(base, "f") {
			return base
		}
		return base + "fe"
	case strings.HasSuffix(word, "xes"),
		strings.HasSuffix(word, "ches"),
		strings.HasSuffix(word, "shes"):
		// boxes -> box, addresses -> address
		return word[:len(word)-2]
	case strings.HasSuffix(word, "zes"):
		// quizzes -> quiz
		return word[:len(word)-3]
	case strings.HasSuffix(word, "oes"):
		// tomatoes -> tomato, heroes -> hero
		return word[:len(word)-2]
	case strings.HasSuffix(word, "s") && len(word) > 1:
		// generic fallback: users -> user, tables -> table
		return word[:len(word)-1]
	}

	return word
}

// toPascalCase converts snake_case to PascalCase
func toPascalCase(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}

// toCamelCase converts snake_case to camelCase
func toCamelCase(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		if len(p) > 0 {
			if i == 0 {
				// first word stays lowercase
				parts[i] = strings.ToLower(p)
			} else {
				parts[i] = strings.ToUpper(p[:1]) + p[1:]
			}
		}
	}
	return strings.Join(parts, "")
}

var serviceTemplates = map[string]string{
	"creator": `package service

import (
	"context"
	"gin-starter/common/errors"
	"gin-starter/config"
	commonEntity "gin-starter/entity"
	"gin-starter/modules/{{.Schema}}/entity"
	"gin-starter/modules/{{.Schema}}/resource"
	"gin-starter/modules/{{.Schema}}/{{.Version}}/repository"
	"time"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	"gorm.io/gorm"
)

// {{.EntityUpper}}Creator handles creation logic for {{.EntityUpper}}
type {{.EntityUpper}}Creator struct {
	cfg           config.Config
	{{.EntityCamelCase}}Creator repository.{{.EntityUpper}}CreatorRepositoryUseCase
	{{.EntityCamelCase}}Finder  repository.{{.EntityUpper}}FinderRepositoryUseCase
	{{.EntityCamelCase}}Updater repository.{{.EntityUpper}}UpdaterRepositoryUseCase
	cloudStorage  interfaces.CloudStorageUseCase
}

// {{.EntityUpper}}CreatorUseCase defines the creation use case
type {{.EntityUpper}}CreatorUseCase interface {
	Create{{.EntityUpper}}(ctx context.Context, orgUnitID uuid.UUID, req resource.Create{{.EntityUpper}}Request, executorID uuid.UUID) (*entity.{{.EntityUpper}}, error)
}

// New{{.EntityUpper}}Creator returns a new {{.EntityUpper}}Creator
func New{{.EntityUpper}}Creator(
	cfg config.Config,
	{{.EntityCamelCase}}Creator repository.{{.EntityUpper}}CreatorRepositoryUseCase,
	{{.EntityCamelCase}}Finder repository.{{.EntityUpper}}FinderRepositoryUseCase,
	{{.EntityCamelCase}}Updater repository.{{.EntityUpper}}UpdaterRepositoryUseCase,
	cloudStorage  interfaces.CloudStorageUseCase,
) *{{.EntityUpper}}Creator {
	return &{{.EntityUpper}}Creator{
		cfg:             cfg,
		{{.EntityCamelCase}}Creator: {{.EntityCamelCase}}Creator,
		{{.EntityCamelCase}}Finder:  {{.EntityCamelCase}}Finder,
		{{.EntityCamelCase}}Updater: {{.EntityCamelCase}}Updater,
		cloudStorage:  cloudStorage,
	}
}

// Create{{.EntityUpper}} creates a new {{.EntityUpper}}
// Handles duplication check and revives soft-deleted records if needed
func (svc *{{.EntityUpper}}Creator) Create{{.EntityUpper}}(ctx context.Context, orgUnitID uuid.UUID, req resource.Create{{.EntityUpper}}Request, executorID uuid.UUID) (*entity.{{.EntityUpper}}, error) {
	// check if entity already exists (active)
	existing, err := svc.{{.EntityCamelCase}}Finder.FindByUniqueField(ctx, orgUnitID, req, false) // customize FindByUniqueField for each entity (e.g., email for User)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.ErrAlreadyExists
	}

	// check if entity exists but soft-deleted
	deleted, err := svc.{{.EntityCamelCase}}Finder.FindByUniqueField(ctx, orgUnitID, req, true)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	if deleted != nil {
		// revive the entity by resetting DeletedAt
		updated := &entity.{{.EntityUpper}}{
			Auditable: commonEntity.Auditable{
				DeletedAt: gorm.DeletedAt{
					Time:  time.Now(),
					Valid: false,
				},
			},
		}

		if err := copier.CopyWithOption(&deleted, &updated, copier.Option{
			IgnoreEmpty: true,
			DeepCopy:    true,
		}); err != nil {
			return nil, errors.Wrap(err, errors.ErrInternal)
		}

		if err := svc.{{.EntityCamelCase}}Updater.Update(ctx, deleted); err != nil {
			return nil, errors.Wrap(err, errors.ErrInternal)
		}

		return deleted, nil
	}

	// Parse request -> entity
	{{.EntityCamelCase}} := entity.New{{.EntityUpper}}()

	// otherwise create new
	if err := svc.{{.EntityCamelCase}}Creator.CreateOrUpdate(ctx, {{.EntityCamelCase}}); err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return {{.EntityCamelCase}}, nil
}
`,

	"finder": `package service

import (
	"context"
	"gin-starter/common/errors"
	"gin-starter/common/interfaces"
	"gin-starter/config"
	"gin-starter/modules/{{.Schema}}/entity"
	"gin-starter/modules/{{.Schema}}/{{.Version}}/repository"
	commonResource "gin-starter/resource"
	"github.com/google/uuid"
)

// {{.EntityUpper}}Finder handles find logic for {{.EntityUpper}}
type {{.EntityUpper}}Finder struct {
	cfg          config.Config
	repo         repository.{{.EntityUpper}}FinderRepositoryUseCase
	cloudStorage interfaces.CloudStorageUseCase
}

// {{.EntityUpper}}FinderUseCase defines the find use case
type {{.EntityUpper}}FinderUseCase interface {
	// Get{{.EntityUpper}}ByID retrieves a {{.EntityUpper}} by ID
	Get{{.EntityUpper}}ByID(ctx context.Context, orgUnitID uuid.UUID, id string, executorID uuid.UUID) (*entity.{{.EntityUpper}}, error)
	// GetAll{{.EntityUpper}}s retrieves all {{.EntityLower}}s
	GetAll{{.EntityUpper}}s(ctx context.Context, orgUnitID uuid.UUID, limit, offset int, executorID uuid.UUID) ([]*entity.{{.EntityUpper}}, *commonResource.Meta, error)
}

// New{{.EntityUpper}}Finder returns a new {{.EntityUpper}}Finder
func New{{.EntityUpper}}Finder(cfg config.Config, repo repository.{{.EntityUpper}}FinderRepositoryUseCase, cloudStorage interfaces.CloudStorageUseCase) *{{.EntityUpper}}Finder {
	return &{{.EntityUpper}}Finder{cfg: cfg, repo: repo, cloudStorage: cloudStorage}
}

// Get{{.EntityUpper}}ByID retrieves a {{.EntityUpper}} by ID
func (svc *{{.EntityUpper}}Finder) Get{{.EntityUpper}}ByID(ctx context.Context, orgUnitID uuid.UUID, id string, executorID uuid.UUID) (*entity.{{.EntityUpper}}, error) {
	result, err := svc.repo.FindByID(ctx, orgUnitID, uuid.MustParse(id), false)
	if err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return result, nil
}

// GetAll{{.EntityUpper}}s retrieves all {{.EntityLower}}s
func (svc *{{.EntityUpper}}Finder) GetAll{{.EntityUpper}}s(ctx context.Context, orgUnitID uuid.UUID, limit, offset int, executorID uuid.UUID) ([]*entity.{{.EntityUpper}}, *commonResource.Meta, error) {
	records, meta, _ := svc.repo.FindAll(ctx, orgUnitID, limit, offset)

	return records, meta, nil
}
`,

	"updater": `package service

import (
	"context"
	"gin-starter/common/errors"
	"gin-starter/common/sqlconv"
	"gin-starter/config"
	commonEntity "gin-starter/entity"
	"gin-starter/modules/{{.Schema}}/entity"
	"gin-starter/modules/{{.Schema}}/resource"
	"gin-starter/modules/{{.Schema}}/{{.Version}}/repository"
	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

// {{.EntityUpper}}Updater handles update logic for {{.EntityUpper}}
type {{.EntityUpper}}Updater struct {
	cfg           config.Config
	{{.EntityCamelCase}}Finder  repository.{{.EntityUpper}}FinderRepositoryUseCase
	{{.EntityCamelCase}}Updater repository.{{.EntityUpper}}UpdaterRepositoryUseCase
	cloudStorage  interfaces.CloudStorageUseCase
}

// {{.EntityUpper}}UpdaterUseCase defines the update use case
type {{.EntityUpper}}UpdaterUseCase interface {
	Update{{.EntityUpper}}(ctx context.Context, orgUnitID uuid.UUID, id uuid.UUID, req resource.Update{{.EntityUpper}}Request, executorID uuid.UUID) (*entity.{{.EntityUpper}}, error)
}

// New{{.EntityUpper}}Updater returns a new {{.EntityUpper}}Updater
func New{{.EntityUpper}}Updater(
	cfg config.Config,
	{{.EntityCamelCase}}Finder repository.{{.EntityUpper}}FinderRepositoryUseCase,
	{{.EntityCamelCase}}Updater repository.{{.EntityUpper}}UpdaterRepositoryUseCase,
	cloudStorage  interfaces.CloudStorageUseCase,
) *{{.EntityUpper}}Updater {
	return &{{.EntityUpper}}Updater{
		cfg:           cfg,
		{{.EntityCamelCase}}Finder:  {{.EntityCamelCase}}Finder,
		{{.EntityCamelCase}}Updater: {{.EntityCamelCase}}Updater,
		cloudStorage:  cloudStorage,
	}
}

// Update{{.EntityUpper}} updates an existing {{.EntityUpper}}
func (svc *{{.EntityUpper}}Updater) Update{{.EntityUpper}}(ctx context.Context, orgUnitID uuid.UUID, id uuid.UUID, req resource.Update{{.EntityUpper}}Request, executorID uuid.UUID) (*entity.{{.EntityUpper}}, error) {
	{{.EntityCamelCase}}, err := svc.{{.EntityCamelCase}}Finder.FindByID(ctx, orgUnitID, id, false)
	if err != nil {
		return nil, err
	}

	updated := &entity.{{.EntityUpper}}{
		ID: id,
		// map fields from request -> entity
		// Example (you can extend for each entity):
		// Name:  req.Name,
		// Email: req.Email,
		// DOB:   sqlconv.StringToNullTime(req.DOB),
		Auditable: commonEntity.Auditable{
			UpdatedBy: sqlconv.StringToNullString(executorID.String()),
		},
	}

	// copy values into the existing entity
	if err := copier.CopyWithOption(&{{.EntityCamelCase}}, &updated, copier.Option{
		IgnoreEmpty: true, // avoids overwriting with zero values
		DeepCopy:    true,
	}); err != nil {
		return nil, err
	}

	if err := svc.{{.EntityCamelCase}}Updater.Update(ctx, {{.EntityCamelCase}}); err != nil {
		return nil, errors.Wrap(err, errors.ErrInternal)
	}

	return {{.EntityCamelCase}}, nil
}
`,

	"deleter": `package service

import (
	"context"
	"gin-starter/common/errors"
	"gin-starter/config"
	"gin-starter/modules/{{.Schema}}/{{.Version}}/repository"
	"github.com/google/uuid"
)

// {{.EntityUpper}}Deleter handles delete logic for {{.EntityUpper}}
type {{.EntityUpper}}Deleter struct {
	cfg  config.Config
	{{.EntityCamelCase}}Deleter repository.{{.EntityUpper}}DeleterRepositoryUseCase
	cloudStorage  interfaces.CloudStorageUseCase
}

// {{.EntityUpper}}DeleterUseCase defines the delete use case
type {{.EntityUpper}}DeleterUseCase interface {
	// Delete{{.EntityUpper}}ByID deletes a {{.EntityUpper}} by ID
	Delete{{.EntityUpper}}ByID(ctx context.Context, orgUnitID uuid.UUID, id string, executorID uuid.UUID) error
}

// New{{.EntityUpper}}Deleter returns a new {{.EntityUpper}}Deleter
func New{{.EntityUpper}}Deleter(
	cfg config.Config, 
	{{.EntityCamelCase}}Deleter repository.{{.EntityUpper}}DeleterRepositoryUseCase,
	cloudStorage  interfaces.CloudStorageUseCase,
) *{{.EntityUpper}}Deleter {
	return &{{.EntityUpper}}Deleter{
		cfg: cfg, 
		{{.EntityCamelCase}}Deleter: {{.EntityCamelCase}}Deleter,
		cloudStorage:  cloudStorage,
	}
}

// Delete{{.EntityUpper}}ByID deletes a {{.EntityUpper}} by ID
func (svc *{{.EntityUpper}}Deleter) Delete{{.EntityUpper}}ByID(ctx context.Context, orgUnitID uuid.UUID, id string, executorID uuid.UUID) error {
	if err := svc.{{.EntityCamelCase}}Deleter.Delete(ctx, uuid.MustParse(id), executorID); err != nil {
		return errors.Wrap(err, errors.ErrInternal)
	}
	return nil
}
`,
}

func GenerateServices(schema, version, entity string) error {
	// Normalize to singular
	singular := singularize(entity)    // "mst_category"
	lower := strings.ToLower(singular) // "mst_category"
	upper := toPascalCase(singular)    // "MstCategory"
	camel := toCamelCase(singular)     // mstCategory

	data := ServiceData{
		Schema:          schema,
		Version:         version,
		EntityLower:     strings.ToLower(lower),
		EntityUpper:     strings.Title(upper),
		EntityCamelCase: camel,
	}

	dir := filepath.Join("modules", schema, version, "service")
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}

	for action, tmpl := range serviceTemplates {
		t, err := template.New(action).Parse(tmpl)
		if err != nil {
			return err
		}
		var buf bytes.Buffer
		if err := t.Execute(&buf, data); err != nil {
			return err
		}

		filename := filepath.Join(dir, fmt.Sprintf("%s_%s.service.go", data.EntityLower, action))
		if err := os.WriteFile(filename, buf.Bytes(), 0644); err != nil {
			return err
		}
		fmt.Println("✅ Generated:", filename)
	}
	return nil
}
