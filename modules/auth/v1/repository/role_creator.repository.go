package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"gorm.io/gorm"

	"gin-starter/common/interfaces"
	"gin-starter/modules/auth/entity"
)

// RoleCreatorRepositoryUseCase defines creation operations for Role and its permissions.
type RoleCreatorRepositoryUseCase interface {
	// CreateOrUpdate inserts or updates a Role and its permissions (reviving soft-deleted ones if they exist).
	CreateOrUpdate(ctx context.Context, role *entity.Role, rolePermissions []*entity.RolesPermission) error
	// CreateRolePermission creates a single role_permission record.
	CreateRolePermission(ctx context.Context, rp *entity.RolesPermission) error
}

// RoleCreatorRepository implements RoleCreatorRepositoryUseCase using GORM.
type RoleCreatorRepository struct {
	db    *gorm.DB
	cache interfaces.Cacheable
}

// NewRoleCreatorRepository constructs a RoleCreatorRepository.
func NewRoleCreatorRepository(db *gorm.DB, cache interfaces.Cacheable) *RoleCreatorRepository {
	return &RoleCreatorRepository{db: db, cache: cache}
}

// CreateOrUpdate inserts or updates a Role and its permissions (reviving soft-deleted ones if they exist).
func (r *RoleCreatorRepository) CreateOrUpdate(ctx context.Context, role *entity.Role, rolePermissions []*entity.RolesPermission) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Handle Role (create or revive)
		var existing *entity.Role
		if err := tx.Unscoped().Where("name = ? AND org_unit_id = ?", role.Name, role.OrgUnitID).First(&existing).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.Wrap(err, "[RoleCreatorRepository-CreateOrUpdate] failed to check existing role")
		}

		if existing.ID != uuid.Nil {
			role.ID = existing.ID // keep same ID (avoid delete/recreate)
			// Revive if soft-deleted
			if existing.DeletedAt.Valid {
				if err := tx.Model(&existing).Unscoped().Update("deleted_at", nil).Error; err != nil {
					return errors.Wrap(err, "[RoleCreatorRepository-CreateOrUpdate] failed to restore soft-deleted role")
				}
			}
			// Update data
			if err := tx.Model(&existing).Updates(role).Error; err != nil {
				return errors.Wrap(err, "[RoleCreatorRepository-CreateOrUpdate] failed to update existing role")
			}
		} else {
			if err := tx.Create(role).Error; err != nil {
				return errors.Wrap(err, "[RoleCreatorRepository-CreateOrUpdate] failed to create role")
			}
		}

		// Prepare Role Permissions
		if len(rolePermissions) == 0 {
			return nil
		}

		// Ensure all RoleIDs are correct
		for _, rp := range rolePermissions {
			rp.RoleID = role.ID
		}

		// Fetch all existing (including soft-deleted) role_permissions for this role
		var existingPerms []entity.RolesPermission
		if err := tx.Unscoped().
			Where("role_id = ?", role.ID).
			Find(&existingPerms).Error; err != nil {
			return errors.Wrap(err, "[RoleCreatorRepository-CreateOrUpdate] failed to fetch existing role permissions")
		}

		// Build lookup map
		existingMap := make(map[uuid.UUID]entity.RolesPermission)
		for _, ep := range existingPerms {
			existingMap[ep.PermissionID] = ep
		}

		// Determine which to revive or insert
		var toRevive []uuid.UUID
		var toInsert []*entity.RolesPermission

		for _, rp := range rolePermissions {
			existing, ok := existingMap[rp.PermissionID]

			switch {
			case ok && existing.DeletedAt.Valid:
				// Soft-deleted → revive
				toRevive = append(toRevive, rp.PermissionID)
			case !ok:
				// Not exists at all → insert new
				toInsert = append(toInsert, rp)
			default:
				// Already active → do nothing
			}
		}

		// Revive only those soft-deleted permissions present in request
		if len(toRevive) > 0 {
			if err := tx.Unscoped().
				Model(&entity.RolesPermission{}).
				Where("role_id = ? AND permission_id IN ?", role.ID, toRevive).
				Update("deleted_at", nil).Error; err != nil {
				return errors.Wrap(err, "[RoleCreatorRepository-CreateOrUpdate] failed to revive role permissions")
			}
		}

		// Insert only new ones that don’t exist
		if len(toInsert) > 0 {
			if err := tx.Create(&toInsert).Error; err != nil {
				return errors.Wrap(err, "[RoleCreatorRepository-CreateOrUpdate] failed to insert new role permissions")
			}
		}

		return nil
	})
}

// CreateRolePermission creates a single role_permission record.
func (r *RoleCreatorRepository) CreateRolePermission(ctx context.Context, rp *entity.RolesPermission) error {
	if err := r.db.WithContext(ctx).Create(rp).Error; err != nil {
		return errors.Wrap(err, "[RoleCreatorRepository-CreateRolePermission] failed to create role_permission")
	}
	return nil
}
