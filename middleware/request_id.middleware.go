package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ContextRequestIDKey is the key used to store request ID in the context
const ContextRequestIDKey = "requestID"

// RequestIDMiddleware creates a gin middleware that generates and propagates request IDs
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := uuid.New().String()

		// Set in Gin context
		c.Set(ContextRequestIDKey, requestID)

		// Propagate via header
		c.Writer.Header().Set("X-Request-ID", requestID)

		c.Next()
	}
}
