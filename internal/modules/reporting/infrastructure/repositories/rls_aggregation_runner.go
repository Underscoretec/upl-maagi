package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"maagi/internal/shared/infrastructure/database"
)

// SQLRLSAggregationRunner is the production services.RLSAggregationRunner. It
// runs fn inside a tenant-scoped RLS transaction on a database/sql handle (the
// aggregators read RLS-protected tables — rental.*, financial.*, owner.* — via
// *sql over database.RLSConnFromContext, so they must see app.current_tenant_id).
//
// This replaces the former GORM-backed runner: it opens a *sql.Tx on the pgx
// pool's stdlib handle, SET LOCAL ROLE to the execution role + sets the tenant
// GUC (both tx-local, so nothing leaks back to the pooled connection), stashes
// the tx on ctx via database.ContextWithRLSConn, runs fn, and commits. No GORM.
type SQLRLSAggregationRunner struct {
	sqlDB *sql.DB
}

// NewSQLRLSAggregationRunner constructs the runner over a database/sql handle
// (in production, pgx's stdlib.OpenDBFromPool over the RLS-subject pilot pool).
func NewSQLRLSAggregationRunner(sqlDB *sql.DB) *SQLRLSAggregationRunner {
	return &SQLRLSAggregationRunner{sqlDB: sqlDB}
}

// Run executes fn with a tenant RLS context established on ctx.
func (r *SQLRLSAggregationRunner) Run(ctx context.Context, tenantID string, fn func(ctx context.Context) error) (err error) {
	if tenantID == "" {
		return fn(ctx) // no tenant isolation needed
	}

	tx, err := r.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin rls tx: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	// SET LOCAL ROLE to the execution role (defense in depth; matches
	// beginTenantTx). Empty role (some test harnesses) → no SET ROLE.
	if role := database.GetExecutionRole(); role != "" {
		if _, err = tx.ExecContext(ctx, `SET LOCAL ROLE "`+role+`"`); err != nil {
			return fmt.Errorf("set local role %s: %w", role, err)
		}
	}
	// Tenant GUC (tx-local).
	if _, err = tx.ExecContext(ctx,
		"SELECT set_config('app.current_tenant_id', $1, true), set_config('app.current_user_role', '', true)",
		tenantID,
	); err != nil {
		return fmt.Errorf("set tenant GUC: %w", err)
	}

	if err = fn(database.ContextWithRLSConn(ctx, tx)); err != nil {
		return err
	}
	err = tx.Commit()
	return err
}
