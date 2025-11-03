// Package auth provides auth
package main

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"gin-starter/common/constant"
	"gin-starter/common/helper"
	"gin-starter/common/sqlconv"
	"gin-starter/config"
	"gin-starter/entity"
	authEntity "gin-starter/modules/auth/entity"
)

func main() {
	cfg, err := config.LoadConfig(".env")
	checkError(err)

	db, err := helper.NewPostgresGormDB(&cfg.Postgres)
	checkError(err)

	sysUser := uuid.MustParse(constant.SystemUUID)

	// =====================
	// Organization setup
	// =====================
	org := authEntity.Organization{
		ID:        uuid.New(),
		Name:      "LX Corp",
		Auditable: entity.NewAuditable(sysUser),
	}
	unit := authEntity.OrgUnit{
		ID:        uuid.New(),
		Name:      "Head Office",
		Auditable: entity.NewAuditable(sysUser),
	}
	db.FirstOrCreate(&org, authEntity.Organization{Name: org.Name})
	db.FirstOrCreate(&unit, authEntity.OrgUnit{Name: unit.Name, OrgID: org.ID})

	// =====================
	// Roles & default users
	// =====================
	roleNames := []string{"Trainee", "Trainer", "Organization", "Director", "HR", "Manager", "Admin"}
	roles := make(map[string]authEntity.Role)
	users := make(map[string]authEntity.User)

	for _, name := range roleNames {
		role := authEntity.Role{
			ID:          uuid.New(),
			OrgUnitID:   unit.ID,
			Name:        name,
			Description: sqlconv.StringToNullString(fmt.Sprintf("%s role", name)),
			Auditable:   entity.NewAuditable(sysUser),
		}
		db.FirstOrCreate(&role, authEntity.Role{Name: role.Name, OrgUnitID: unit.ID})
		roles[name] = role

		// Create default login user for each role
		pass, _ := bcrypt.GenerateFromPassword([]byte(fmt.Sprintf("%s123", strings.ToLower(name))), bcrypt.DefaultCost)
		email := fmt.Sprintf("%s@example.com", strings.ToLower(name))
		// lowercase email for LearnXpert Admin
		if name == "Admin" {
			email = "admin@example.com"
		}
		user := authEntity.User{
			ID:        uuid.New(),
			OrgUnitID: unit.ID,
			Name:      fmt.Sprintf("%s User", name),
			Email:     email,
			Password:  string(pass),
			Status:    "ACTIVATED",
			Auditable: entity.NewAuditable(sysUser),
		}
		db.FirstOrCreate(&user, authEntity.User{Email: user.Email})
		users[name] = user

		// Link user to role
		userRole := authEntity.UserRole{
			ID:        uuid.New(),
			UserID:    user.ID,
			RoleID:    role.ID,
			Auditable: entity.NewAuditable(sysUser),
		}
		db.FirstOrCreate(&userRole, authEntity.UserRole{UserID: user.ID, RoleID: role.ID})
	}

	// =====================
	// Permissions (from full list)
	// =====================
	fullPerms := getFullPermissionList()
	var allPerms []authEntity.Permission

	for _, p := range fullPerms {
		perm := authEntity.Permission{
			ID:          uuid.New(),
			Key:         p.Key,
			Description: sqlconv.StringToNullString(p.Description),
			Auditable:   entity.NewAuditable(sysUser),
		}
		db.FirstOrCreate(&perm, authEntity.Permission{Key: perm.Key})
		allPerms = append(allPerms, perm)
	}

	// =====================
	// Role-Permission mapping logic
	// =====================
	for _, role := range roles {
		for _, perm := range allPerms {
			assign := shouldAssignPermission(role.Name, perm.Key)
			if assign {
				rp := authEntity.RolesPermission{
					ID:           uuid.New(),
					RoleID:       role.ID,
					PermissionID: perm.ID,
					Auditable:    entity.NewAuditable(sysUser),
				}
				db.FirstOrCreate(&rp, authEntity.RolesPermission{RoleID: role.ID, PermissionID: perm.ID})
			}
		}
	}

	fmt.Println("✅ Database seeded successfully!")

	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}

type PermSeed struct {
	Key         string
	Description string
}

func getFullPermissionList() []PermSeed {
	return []PermSeed{
		{"dashboard:view", "Can view dashboard overview"},
		{"dashboard:analytics:view", "Can view dashboard analytics"},
		{"dashboard:analytics:export", "Can export dashboard analytics"},
		{"dashboard:manage", "Full dashboard access"},
		{"system:settings:view", "Can view system settings"},
		{"system:settings:update", "Can update system settings"},
		{"system:backup", "Can perform backups"},
		{"system:audit:view", "Can view system audit logs"},
		{"system:logs:view", "Can view system logs"},
		{"system:manage", "Full system administration access"},
	}
}

func shouldAssignPermission(roleName, permKey string) bool {
	roleName = strings.ToLower(roleName)

	// Permission management is restricted to admin only
	if strings.HasPrefix(permKey, "permission:") && roleName != "admin" {
		return false
	}

	switch roleName {
	case "admin":
		// Admin gets full permissions
		return true

	case "director", "manager", "hr", "organization":
		// These roles get everything except system-level and permission-related permissions
		return !strings.HasPrefix(permKey, "system:")

	case "trainer":
		// Trainers get course, orbit, and schedule related permissions
		return strings.Contains(permKey, "course:") ||
			strings.Contains(permKey, "orbit:") ||
			strings.Contains(permKey, "schedule:")

	case "trainee":
		// Trainees get all view-only permissions except system, role, and permission
		if strings.Contains(permKey, ":view") {
			if strings.HasPrefix(permKey, "system:") ||
				strings.HasPrefix(permKey, "role:") ||
				strings.HasPrefix(permKey, "permission:") {
				return false
			}
			return true
		}
		return false

	default:
		return false
	}
}
