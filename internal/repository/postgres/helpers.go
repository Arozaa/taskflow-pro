package postgres

import (
	"strings"
)

// isUniqueViolation returns true if the error is a PostgreSQL unique constraint violation.
// PostgreSQL error code 23505 = unique_violation.
// We check the error message string since the pq driver embeds the code there.
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "23505") ||
		strings.Contains(err.Error(), "unique constraint") ||
		strings.Contains(err.Error(), "duplicate key")
}
