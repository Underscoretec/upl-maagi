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
// cleanup is a system-level (cross-tenant) task, so both queries run through
// database.RunInSystemTx (system role, no tenant GUC) over reporting.report_executions.
type PgxResultCleanupStore struct {
	pool *pgxpool.Pool
}

// NewPgxResultCleanupStore constructs the store over the RLS-fenced pool.
func NewPgxResultCleanupStore(pool *pgxpool.Pool) *PgxResultCleanupStore {
	return &PgxResultCleanupStore{pool: pool}
}

// FindExpiredResults returns up to limit executions with an expired result blob,
// oldest-expiry first.
func (s *PgxResultCleanupStore) FindExpiredResults(ctx context.Context, limit int) ([]reportingServices.ExpiredResult, error) {
	var out []reportingServices.ExpiredResult
	err := database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, qErr := tx.Query(ctx, `
			SELECT id::text, tenant_id::text, output_path
			FROM reporting.report_executions
			WHERE result_expires_at IS NOT NULL
			  AND result_expires_at < $1
			  AND output_path IS NOT NULL
			  AND output_path != ''
			ORDER BY result_expires_at ASC
			LIMIT $2`,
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

// ClearResultPointers wipes output_path/output_url on the execution row.
func (s *PgxResultCleanupStore) ClearResultPointers(ctx context.Context, executionID string) error {
	return database.RunInSystemTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE reporting.report_executions
			SET output_path = '', output_url = '', updated_at = $1
			WHERE id = $2::uuid`,
			time.Now(), executionID)
		return err
	})
}
