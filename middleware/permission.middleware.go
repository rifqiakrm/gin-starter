package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-starter/common/errors"
)

// RequirePermission enforces one or more permissions (any of them is enough)
func RequirePermission(required ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		perms, ok := GetPermissions(c)

		fmt.Println("testing")
		if !ok || !hasAnyPermission(perms, required) {
			c.JSON(http.StatusForbidden, errors.Wrap(nil, errors.ErrForbidden).Response())
			c.Abort()
			return
		}
		c.Next()
	}
}

// Check if user has any of the required permissions
func hasAnyPermission(userPerms []string, required []string) bool {
	permSet := make(map[string]struct{}, len(userPerms))
	for _, p := range userPerms {
		permSet[p] = struct{}{}
	}
	for _, r := range required {
		if _, ok := permSet[r]; ok {
			return true
		}
	}
	return false
}
