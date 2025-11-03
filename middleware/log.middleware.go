package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	commonError "gin-starter/common/errors"
)

const maxBodyLogSize = 2048 // Limit for logging bodies

// Sensitive field masking
var sensitiveFields = []string{
	"password", "token", "secret", "key",
}

func maskSensitiveData(body []byte) []byte {
	str := string(body)
	for _, field := range sensitiveFields {
		re := regexp.MustCompile(`"` + field + `"\s*:\s*"([^"]+)"`)
		str = re.ReplaceAllString(str, `"`+field+`":"***MASKED***"`)
	}
	return []byte(str)
}

// Detect if byte slice is valid JSON
func isJSON(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	var js json.RawMessage
	return json.Unmarshal(b, &js) == nil
}

// Read limited body for safety
func readLimitedBody(r io.ReadCloser) ([]byte, io.ReadCloser) {
	if r == nil {
		return nil, r
	}
	body, _ := io.ReadAll(io.LimitReader(r, maxBodyLogSize))
	return body, io.NopCloser(bytes.NewBuffer(body))
}

// LogErrorMiddleware creates a gin middleware for structured error logging
func LogErrorMiddleware(logger zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Request body capture (restore later)
		reqBody, newReq := readLimitedBody(c.Request.Body)
		c.Request.Body = newReq
		reqBody = maskSensitiveData(reqBody)

		// Capture response writer
		blw := &bodyLogWriter{ResponseWriter: c.Writer, body: bytes.NewBuffer([]byte{})}
		c.Writer = blw

		c.Next()
		latency := time.Since(start)

		// Get context
		userID := c.GetString(ContextUserIDKey)
		orgID := c.GetString(ContextOrgIDKey)
		orgUnitID := c.GetString(ContextOrgUnitIDKey)
		requestID := c.GetString("requestID")

		endpoint := c.FullPath()
		if endpoint == "" {
			endpoint = c.Request.URL.Path
		}

		// Common log fields
		logEvt := logger.With().
			Str("request_id", requestID).
			Str("user_id", userID).
			Str("org_id", orgID).
			Str("org_unit_id", orgUnitID).
			Int("status", c.Writer.Status()).
			Str("method", c.Request.Method).
			Str("endpoint", endpoint).
			Dur("latency_ms", latency).
			Str("ip", c.ClientIP()).
			Str("user_agent", c.Request.UserAgent())

		// Add request body (if text/json)
		if isJSON(reqBody) {
			logEvt = logEvt.RawJSON("request_body", reqBody)
		} else {
			logEvt = logEvt.Str("request_body", string(reqBody))
		}

		// Add response body (if text/json)
		respBytes := maskSensitiveData(blw.body.Bytes())
		if isJSON(respBytes) {
			logEvt = logEvt.RawJSON("response_body", respBytes)
		} else {
			logEvt = logEvt.Str("response_body", string(respBytes))
		}

		log := logEvt.Logger()

		// Handle application-defined errors
		for _, e := range c.Errors {
			var appErr *commonError.AppError
			if errors.As(e.Err, &appErr) {
				ev := log.Error().
					Str("error_code", appErr.Code).
					Str("error_message", appErr.Message)

				if appErr.Err != nil {
					ev = ev.Err(appErr.Err)
				}

				// Optional stacktrace only in Debug mode
				if logger.GetLevel() <= zerolog.DebugLevel {
					ev.Stack()
				}

				ev.Msg("application error")
				return
			}
		}

		// Unexpected internal errors
		if len(c.Errors) > 0 {
			log.Error().
				Str("error", c.Errors.String()).
				Msg("unexpected internal server error")
		}
	}
}

// Custom ResponseWriter to capture body
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}
