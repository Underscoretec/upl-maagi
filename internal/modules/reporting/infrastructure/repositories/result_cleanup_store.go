package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	reportingServices "maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/infrastructure/database"
)

// PgxResultCleanupStore is the production services.ExpiredResultStore. Result
// cleanup is a system-level (cross-agency) task: it finds expired results through
// a SECURITY DEFINER function (no agency set), then clears each one under its
// own agency, since reporting.report_executions is under RLS.
type PgxResultCleanupStore struct {
	pool *pgxpool.Pool
}

// NewPgxResultCleanupStore constructs the store over the RLS-fenced pool.
func NewPgxResultCleanupStore(pool *pgxpool.Pool) *PgxResultCleanupStore {
	return &PgxResultCleanupStore{pool: pool}
}

// FindExpiredResults returns up to limit executions with an expired result blob,
// oldest-expiry first, across agencies. report_executions is under RLS, and no
// agency is set here, so it reads through the SECURITY DEFINER function
// reporting.find_expired_report_results (id, tenant_id and output_path only).
func (s *PgxResultCleanupStore) FindExpiredResults(ctx context.Context, limit int) ([]reportingServices.ExpiredResult, error) {
	var out []reportingServices.ExpiredResult
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, qErr := tx.Query(ctx,
			`SELECT id::text, tenant_id::text, output_path FROM reporting.find_expired_report_results($1, $2)`,
			time.Now(), limit)
		if qErr != nil {
			return qErr
		}
		defer rows.Close()
		for rows.Next() {
			var r reportingServices.ExpiredResult
			if scanErr := rows.Scan(&r.ID, &r.TenantID, &r.Path); scanErr != nil {
				return scanErr
			}
			out = append(out, r)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ClearResultPointers wipes output_path/output_url on the execution row, under
// the execution's own agency (RLS scopes the update to it).
func (s *PgxResultCleanupStore) ClearResultPointers(ctx context.Context, tenantID, executionID string) error {
	return database.InTenantTx(ctx, s.pool, tenantID, database.UserRoleFromContext(ctx), func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE reporting.report_executions
			SET output_path = '', output_url = '', updated_at = $1
			WHERE id = $2::uuid`,
			time.Now(), executionID)
		return err
	})
}
