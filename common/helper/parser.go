package helper

import (
	"database/sql"
	"time"

	"github.com/google/uuid"

	"gin-starter/common/constant"
)

// Helper functions for safe type conversions

// SafeUUIDToString safely converts UUID to string, returns empty string if zero value
func SafeUUIDToString(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}

// SafeNullStringToString safely converts sql.NullString to string
func SafeNullStringToString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

// SafeNullInt64ToInt64 safely converts sql.NullInt64 to int64
func SafeNullInt64ToInt64(ni sql.NullInt64) int64 {
	if ni.Valid {
		return ni.Int64
	}
	return 0
}

// SafeTimeToString safely converts time.Time to formatted string
func SafeTimeToString(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(constant.DefaultTimeFormat)
}

// SafeStringToUUID safely converts string to UUID, returns nil if empty/invalid
func SafeStringToUUID(s string) *uuid.UUID {
	if s == "" {
		return nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return nil
	}
	return &id
}

// SafeStringToNullString safely converts string to sql.NullString
func SafeStringToNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}

// SafeInt64ToNullInt64 safely converts int64 to sql.NullInt64
func SafeInt64ToNullInt64(i int64) sql.NullInt64 {
	if i == 0 {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: i, Valid: true}
}

// Safe helper functions

// SafeNullStringToEmpty converts sql.NullString to string safely
func SafeNullStringToEmpty(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

// SafeNullInt64ToInt converts sql.NullInt64 to int with default value
func SafeNullInt64ToInt(ni sql.NullInt64, defaultValue int) int {
	if ni.Valid {
		return int(ni.Int64)
	}
	return defaultValue
}

// SafeMapToUUID safely extracts UUID from map
func SafeMapToUUID(m map[string]interface{}, key string) uuid.UUID {
	if val, exists := m[key]; exists {
		if str, ok := val.(string); ok && str != "" {
			if id, err := uuid.Parse(str); err == nil {
				return id
			}
		}
	}
	return uuid.Nil
}

// SafeMapToString safely extracts string from map
func SafeMapToString(m map[string]interface{}, key string) string {
	if val, exists := m[key]; exists {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

// SafeNullStringToPointer safely converts sql.NullString to *string
func SafeNullStringToPointer(ns sql.NullString) *string {
	if ns.Valid && ns.String != "" {
		return &ns.String
	}
	return nil
}
