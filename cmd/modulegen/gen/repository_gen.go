package gen

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// RepositoryData holds template data for repository generation.
type RepositoryData struct {
	Schema      string
	Version     string
	EntityLower string
	EntityUpper string
}

var repositoryTemplates = map[string]string{
	"creator": `package repository

import (
	"context"
	"gin-starter/common/interfaces"
	"gin-starter/modules/{{.Schema}}/entity"
	"time"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// {{.EntityUpper}}CreatorRepositoryUseCase defines the interface for creating or updating {{.EntityLower}} records.
type {{.EntityUpper}}CreatorRepositoryUseCase interface {
	// CreateOrUpdate inserts a new {{.EntityLower}} into the database, or updates it if it already exists.
	CreateOrUpdate(ctx context.Context, e *entity.{{.EntityUpper}}) error
}

// {{.EntityUpper}}CreatorRepository is the GORM implementation of {{.EntityUpper}}CreatorRepository.
type {{.EntityUpper}}CreatorRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// New{{.EntityUpper}}CreatorRepository creates a new {{.EntityUpper}}CreatorRepository.
func New{{.EntityUpper}}CreatorRepository(db *gorm.DB, cache interfaces.Cacheable) *{{.EntityUpper}}CreatorRepository {
	return &{{.EntityUpper}}CreatorRepository{
		db:    db,
		cache: cache,
	}
}

// CreateOrUpdate inserts a new {{.EntityLower}} or updates it if it already exists.
// If the record was soft-deleted, it revives it instead of duplicating.
func (r *{{.EntityUpper}}CreatorRepository) CreateOrUpdate(ctx context.Context, e *entity.{{.EntityUpper}}) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing entity.{{.EntityUpper}}

		// Customize the unique key fields below to match your entity
		err := tx.Unscoped().
			Where("id = ?", e.ID).
			First(&existing).Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Not found → create new
				if err := tx.Create(e).Error; err != nil {
					return errors.Wrap(err, "[{{.EntityUpper}}CreatorRepository-CreateOrUpdate] failed to create {{.EntityLower}}")
				}
				return nil
			}
			// Other DB errors
			return errors.Wrap(err, "[{{.EntityUpper}}CreatorRepository-CreateOrUpdate] failed to query {{.EntityLower}}")
		}

		// Found → check if soft-deleted
		if existing.DeletedAt.Valid {
			existing.DeletedAt.Valid = false
			existing.DeletedAt.Time = time.Time{}
		}

		// Update auditable fields (if applicable)
		existing.UpdatedBy = e.UpdatedBy
		existing.UpdatedAt = e.UpdatedAt

		// Copy other updatable fields (optional customization point)
		// e.g., existing.Name = e.Name, existing.Description = e.Description

		if err := tx.Save(&existing).Error; err != nil {
			return errors.Wrap(err, "[{{.EntityUpper}}CreatorRepository-CreateOrUpdate] failed to update {{.EntityLower}}")
		}

		return nil
	})
}
`,

	"finder": `package repository

import (
	"context"
	"encoding/json"
	"fmt"
	commonCache "gin-starter/common/cache"
	"gin-starter/common/interfaces"
	"gin-starter/modules/{{.Schema}}/entity"
	commonResource "gin-starter/resource"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// {{.EntityUpper}}FinderRepositoryUseCase defines the interface for retrieving {{.EntityLower}} records.
type {{.EntityUpper}}FinderRepositoryUseCase interface {
	// FindByID retrieves a {{.EntityLower}} by its ID.
	// If includeDeleted is true, soft-deleted records will also be considered.
	FindByID(ctx context.Context, orgUnitID uuid.UUID, id uuid.UUID, includeDeleted bool) (*entity.{{.EntityUpper}}, error)
	// FindAll retrieves a list of {{.EntityLower}} records with pagination and meta info.
	FindAll(ctx context.Context, orgUnitID uuid.UUID, limit, offset int) ([]*entity.{{.EntityUpper}}, *commonResource.Meta, error)
	// FindByUniqueField retrieves a {{.EntityLower}} by its unique field
	FindByUniqueField(ctx context.Context, orgUnitID uuid.UUID, uniqueField string, includeDeleted bool) (*entity.{{.EntityUpper}}, error)
}

// {{.EntityUpper}}FinderRepository is the GORM implementation of {{.EntityUpper}}FinderRepositoryUseCase.
type {{.EntityUpper}}FinderRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// New{{.EntityUpper}}FinderRepository creates a new {{.EntityUpper}}FinderRepository.
func New{{.EntityUpper}}FinderRepository(db *gorm.DB, cache interfaces.Cacheable) *{{.EntityUpper}}FinderRepository {
	return &{{.EntityUpper}}FinderRepository{
		db:    db,
		cache: cache,
	}
}

// FindByID retrieves a {{.EntityLower}} by its ID.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *{{.EntityUpper}}FinderRepository) FindByID(ctx context.Context, orgUnitID uuid.UUID, id uuid.UUID, includeDeleted bool) (*entity.{{.EntityUpper}}, error) {
	var e entity.{{.EntityUpper}}

	// find on cache
	res, _ := r.cache.Get(fmt.Sprintf(commonCache.{{.EntityUpper}}FindByID, id))

	if res != nil {
		if err := json.Unmarshal(res, &e); err != nil {
			return nil, errors.Wrap(err, "[UserFinderRepository-FindByID] failed to unmarshal user")
		}

		return &e, nil
	}


	query := r.db.WithContext(ctx)
	if includeDeleted {
		query = query.Unscoped()
	}

	if err := query.First(&e, "id = ? AND org_unit_id = ?", id, orgUnitID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "[{{.EntityUpper}}FinderRepository-FindByID] failed to find {{.EntityLower}}")
	}

	_ = r.cache.Set(fmt.Sprintf(commonCache.{{.EntityUpper}}FindByID, e.ID), &e, commonCache.OneHour)

	return &e, nil
}

// FindAll retrieves a list of {{.EntityLower}} records with pagination and meta info.
func (r *{{.EntityUpper}}FinderRepository) FindAll(ctx context.Context, orgUnitID uuid.UUID, limit, offset int) ([]*entity.{{.EntityUpper}}, *commonResource.Meta, error) {
	var (
		list  []*entity.{{.EntityUpper}}
		total int64
	)

	// count total records
	if err := r.db.WithContext(ctx).Model(&entity.{{.EntityUpper}}{}).Where("org_unit_id = ?", orgUnitID).Count(&total).Error; err != nil {
		return nil, nil, errors.Wrap(err, "[{{.EntityUpper}}FinderRepository-FindAll] failed to count {{.EntityLower}} records")
	}

	query := r.db.WithContext(ctx).Model(&entity.{{.EntityUpper}}{})

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&list).Error; err != nil {
		return nil, nil, errors.Wrap(err, "[{{.EntityUpper}}FinderRepository-FindAll] failed to find list of {{.EntityLower}}")
	}

	// build meta
	meta := commonResource.BuildMeta(total, limit, offset)

	return list, meta, nil
}

// FindByUniqueField retrieves a {{.EntityLower}} by its uniqueField.
// If includeDeleted is true, it will also search among soft-deleted records.
func (r *{{.EntityUpper}}FinderRepository) FindByUniqueField(ctx context.Context, orgUnitID uuid.UUID, uniqueField string, includeDeleted bool) (*entity.{{.EntityUpper}}, error) {
	var e entity.{{.EntityUpper}}

	// find on cache
	res, _ := r.cache.Get(fmt.Sprintf(commonCache.{{.EntityUpper}}FindByUniqueField, uniqueField))

	if res != nil {
		if err := json.Unmarshal(res, &e); err != nil {
			return nil, errors.Wrap(err, "[UserFinderRepository-FindByUniqueField] failed to unmarshal user")
		}

		return &e, nil
	}

	query := r.db.WithContext(ctx)
	if includeDeleted {
		query = query.Unscoped()
	}

	if err := query.First(&e, "uniqueField = ? AND org_unit_id = ?", uniqueField, orgUnitID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, errors.Wrap(err, "[{{.EntityUpper}}FinderRepository-FindByUniqueField] failed to find {{.EntityLower}}")
	}

	_ = r.cache.Set(fmt.Sprintf(commonCache.{{.EntityUpper}}FindByUniqueField, uniqueField), &e, commonCache.OneHour)

	return &e, nil
}
`,

	"updater": `package repository

import (
	"context"
	"gin-starter/common/interfaces"
	commonCache "gin-starter/common/cache"
	"gin-starter/modules/{{.Schema}}/entity"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// {{.EntityUpper}}UpdaterRepositoryUseCase defines the interface for updating {{.EntityLower}} records.
type {{.EntityUpper}}UpdaterRepositoryUseCase interface {
	// Update modifies an existing {{.EntityLower}} in the database.
	Update(ctx context.Context, e *entity.{{.EntityUpper}}) error
}

// {{.EntityUpper}}UpdaterRepository is the GORM implementation of {{.EntityUpper}}UpdaterRepository.
type {{.EntityUpper}}UpdaterRepository struct {
	db *gorm.DB
	cache interfaces.Cacheable
}

// New{{.EntityUpper}}UpdaterRepository creates a new {{.EntityUpper}}UpdaterRepository.
func New{{.EntityUpper}}UpdaterRepository(db *gorm.DB, cache interfaces.Cacheable) *{{.EntityUpper}}UpdaterRepository {
	return &{{.EntityUpper}}UpdaterRepository{
		db: db,
		cache: cache,
	}
}

// Update modifies an existing {{.EntityLower}} in the database.
func (r *{{.EntityUpper}}UpdaterRepository) Update(ctx context.Context, e *entity.{{.EntityUpper}}) error {
	if err := r.db.WithContext(ctx).Save(e).Error; err != nil {
		return errors.Wrap(err, "[{{.EntityUpper}}UpdaterRepository-Update] failed to update {{.EntityLower}}")
	}
	
	_ = r.cache.Remove(fmt.Sprintf(commonCache.{{.EntityUpper}}FindByID, e.ID.String()))

	return nil
}
`,

	"deleter": `package repository

import (
	"context"
	"gin-starter/common/interfaces"
	"gin-starter/modules/{{.Schema}}/entity"
	commonCache "gin-starter/common/cache"
	"time"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// {{.EntityUpper}}DeleterRepositoryUseCase defines the interface for soft-deleting {{.EntityLower}} records.
type {{.EntityUpper}}DeleterRepositoryUseCase interface {
	// Delete performs a soft-delete by updating deleted_by and deleted_at fields.
	Delete(ctx context.Context, id, deletedBy uuid.UUID) error
}

// {{.EntityUpper}}DeleterRepository is the GORM implementation of {{.EntityUpper}}DeleterRepository.
type {{.EntityUpper}}DeleterRepository struct {
	db *gorm.DB
	cache interfaces.Cacheable
}

// New{{.EntityUpper}}DeleterRepository creates a new {{.EntityUpper}}DeleterRepository.
func New{{.EntityUpper}}DeleterRepository(db *gorm.DB, cache interfaces.Cacheable) *{{.EntityUpper}}DeleterRepository {
	return &{{.EntityUpper}}DeleterRepository{
		db: db,
		cache: cache,
	}
}

// Delete performs a soft-delete by updating deleted_by and deleted_at fields.
func (r *{{.EntityUpper}}DeleterRepository) Delete(ctx context.Context, id, deletedBy uuid.UUID) error {
	if err := r.db.WithContext(ctx).
		Model(&entity.{{.EntityUpper}}{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"deleted_by": deletedBy,
			"updated_at": time.Now(),
			"deleted_at": time.Now(),
		}).Error; err != nil {
		return errors.Wrap(err, "[{{.EntityUpper}}DeleterRepository-Delete] failed to delete {{.EntityLower}}")
	}
	
	_ = r.cache.Remove(fmt.Sprintf(commonCache.{{.EntityUpper}}FindByID, id.String()))

	return nil
}
`,
}

// GenerateRepositories creates repository code files (creator, finder, updater, deleter)
// for the given schema, version, and entity name. The entity name is automatically
// normalized to singular form for cleaner naming conventions.
func GenerateRepositories(schema, version, entity string) error {
	// Normalize entity to singular
	singular := singularize(entity)
	lower := strings.ToLower(singular)
	upper := toPascalCase(singular)

	data := RepositoryData{
		Schema:      schema,
		Version:     version,
		EntityLower: strings.ToLower(lower),
		EntityUpper: strings.Title(upper),
	}

	dir := filepath.Join("modules", schema, version, "repository")
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}

	for action, tmpl := range repositoryTemplates {
		t, err := template.New(action).Parse(tmpl)
		if err != nil {
			return err
		}
		var buf bytes.Buffer
		if err := t.Execute(&buf, data); err != nil {
			return err
		}

		filename := filepath.Join(dir, fmt.Sprintf("%s_%s.repository.go", data.EntityLower, action))
		if err := os.WriteFile(filename, buf.Bytes(), 0644); err != nil {
			return err
		}
		fmt.Println("✅ Generated:", filename)
	}
	return nil
}
