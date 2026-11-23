package database

import (
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// IsUniqueViolation reports whether err is a PostgreSQL unique-constraint
// violation (SQLSTATE 23505). When constraintName is non-empty, the check is
// scoped to that specific constraint/index name so callers don't accidentally
// treat an unrelated unique-key collision (e.g. a primary key retry) as their
// own idempotency signal.
//
// It first checks the typed pgx driver error (*pgconn.PgError, SQLSTATE 23505),
// then falls back to an error-message substring match so it still recognises a
// violation surfaced by a different driver or wrapped/stringified error —
// mirroring the convention in the financial ledger projector.
func IsUniqueViolation(err error, constraintName string) bool {
	if err == nil {
		return false
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code != "23505" {
			return false
		}
		if constraintName == "" {
			return true
		}
		return pgErr.ConstraintName == constraintName || strings.Contains(pgErr.Message, constraintName)
	}

	msg := err.Error()
	isUnique := strings.Contains(msg, "23505") ||
		strings.Contains(msg, "duplicate key value violates unique constraint")
	if !isUnique {
		return false
	}
	if constraintName == "" {
		return true
	}
	return strings.Contains(msg, constraintName)
}
