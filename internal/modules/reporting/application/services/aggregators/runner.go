package aggregators

import (
	"context"
	"database/sql"

	"maagi/internal/shared/infrastructure/database"
)

// queryRunner is the subset of *sql.DB / *sql.Tx that the aggregators need.
// Both types satisfy this interface, which lets us route raw queries through
// either the GORM-managed pool (no RLS context) or the per-request RLS
// transaction stored in ctx by RunInBackgroundRLSContext.
type queryRunner interface {
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
}

// resolveRunner returns the RLS-bound *sql.Tx if the caller wrapped the
// invocation in database.RunInBackgroundRLSContext, otherwise it falls back
// to the raw *sql.DB the aggregator was constructed with. Aggregators that touch
// RLS-protected tables (rental.rent_payments, rental.leases, rental.renters,
// financial.*) MUST be invoked inside an RLS context — the fallback is only safe
// for tests or schemas without RLS.
func resolveRunner(ctx context.Context, sqlDB *sql.DB) (queryRunner, error) {
	if tx := database.RLSConnFromContext(ctx); tx != nil {
		return tx, nil
	}
	return sqlDB, nil
}
