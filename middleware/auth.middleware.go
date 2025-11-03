// Package middleware provides authentication middleware
package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	commonCache "gin-starter/common/cache"
	"gin-starter/common/errors"
	"gin-starter/common/helper"
	"gin-starter/common/interfaces"
	"gin-starter/config"
	"gin-starter/modules/auth/entity"
)

const (
	// ContextUserIDKey is a constant to store user ID
	ContextUserIDKey = "userID"
	// ContextPermissionsKey is a constant to store user permissions
	ContextPermissionsKey = "permissions"
	// ContextOrgIDKey is a constant to store user org ID
	ContextOrgIDKey = "orgID"
	// ContextOrgUnitIDKey is a constant to store user org ID
	ContextOrgUnitIDKey = "orgUnitID"
)

// Auth returns a middleware that validates JWT, checks Redis for token validity,
// and fetches user permissions.
func Auth(cfg config.Config, cache interfaces.Cacheable) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, errors.ErrInvalidToken.Response())
			c.Abort()
			return
		}

		// Extract token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// Decode JWT
		claims, err := helper.JWTDecode(cfg, tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, errors.Wrap(err, errors.ErrInvalidToken).Response())
			c.Abort()
			return
		}

		if claims.Type != "access" {
			c.JSON(http.StatusUnauthorized, errors.ErrInvalidToken.Response())
			c.Abort()
			return
		}

		// Fetch user permissions from Redis
		permKey := fmt.Sprintf(commonCache.UserPermissionsByUserID, claims.Subject)
		permBytes, _ := cache.Get(permKey)

		var permissions []string
		if permBytes != nil {
			_ = json.Unmarshal(permBytes, &permissions)
		}

		// Fetch user from Redis
		userKey := fmt.Sprintf(commonCache.UserFindByID, claims.Subject)
		userBytes, _ := cache.Get(userKey)

		var user *entity.User
		if userBytes != nil {
			_ = json.Unmarshal(userBytes, &user)
		} else {
			c.JSON(http.StatusUnauthorized, errors.ErrInvalidToken.Response())
			c.Abort()
			return
		}

		// Fetch orgID from Redis
		orgIDKey := fmt.Sprintf(commonCache.UserOrgIDByUserID, claims.Subject)
		orgIDBytes, _ := cache.Get(orgIDKey)

		if orgIDBytes != nil {
			c.Set(ContextOrgIDKey, string(orgIDBytes))
		}

		// Store userID (UUID) and permissions in context
		c.Set(ContextUserIDKey, claims.Subject)
		c.Set(ContextPermissionsKey, permissions)
		c.Set(ContextOrgUnitIDKey, user.OrgUnitID.String())

		c.Next()
	}
}

// GetUserID extracts userID (UUID string) from gin.Context
func GetUserID(c *gin.Context) (uuid.UUID, bool) {
	val, exists := c.Get(ContextUserIDKey)
	if !exists {
		return uuid.Nil, false
	}
	userID, ok := val.(string)
	return uuid.MustParse(userID), ok
}

// GetOrgID extracts orgID (UUID string) from gin.Context
func GetOrgID(c *gin.Context) (uuid.UUID, bool) {
	val, exists := c.Get(ContextOrgIDKey)
	if !exists {
		return uuid.Nil, false
	}
	orgID, ok := val.(string)
	return uuid.MustParse(orgID), ok
}

// GetOrgUnitID extracts orgUnitID (UUID string) from gin.Context
func GetOrgUnitID(c *gin.Context) (uuid.UUID, bool) {
	val, exists := c.Get(ContextOrgUnitIDKey)
	if !exists {
		return uuid.Nil, false
	}
	orgUnitID, ok := val.(string)
	return uuid.MustParse(orgUnitID), ok
}

// GetPermissions extracts permissions slice from gin.Context
func GetPermissions(c *gin.Context) ([]string, bool) {
	val, exists := c.Get(ContextPermissionsKey)
	if !exists {
		return nil, false
	}
	perms, ok := val.([]string)
	return perms, ok
}
