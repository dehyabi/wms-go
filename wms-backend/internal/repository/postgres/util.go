package postgres

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

// IsUniqueViolation detects a Postgres unique constraint error.
// GORM exposes these via gorm.ErrDuplicatedKey in newer versions;
// older versions need string matching on the underlying pg error.
func IsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key") || strings.Contains(msg, "unique constraint") || strings.Contains(msg, "23505")
}
