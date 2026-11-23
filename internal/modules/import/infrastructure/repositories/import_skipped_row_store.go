package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// ImportSkippedRowStore persists per-row import-skip detail in
// import.import_skipped_rows using the RLS-fenced pgx pilot pool. It
// is the pgx (no-GORM) sibling of the still-GORM import job repository: skip
// records are diagnostic metadata written best-effort alongside the job, so they
// intentionally do NOT share the job's GORM transaction. Each call runs in its
// own tenant-scoped pgx tx (sets app.current_tenant_id), so the table's RLS
// policy (tenant_id = app.current_tenant()) both scopes reads and enforces the
// INSERT WITH CHECK.
type ImportSkippedRowStore struct {
	pool *pgxpool.Pool
}

// NewImportSkippedRowStore builds the store over the pilot pgx pool.
func NewImportSkippedRowStore(pool *pgxpool.Pool) *ImportSkippedRowStore {
	return &ImportSkippedRowStore{pool: pool}
}

// SaveSkippedRows inserts the skipped rows for a job in one tenant-scoped tx.
// A nil/empty slice is a no-op (no tx opened).
func (s *ImportSkippedRowStore) SaveSkippedRows(ctx context.Context, tenantID, jobID domain.ID, rows []importDomain.SkippedRow) error {
	if len(rows) == 0 {
		return nil
	}
	return database.RunInTenantTx(ctx, s.pool, tenantID.String(), "", func(ctx context.Context, tx pgx.Tx) error {
		const q = `
			INSERT INTO import.import_skipped_rows
				(tenant_id, job_id, row_number, identifier, reason)
			VALUES ($1, $2, $3, $4, $5)`
		for _, r := range rows {
			if _, err := tx.Exec(ctx, q, tenantID.String(), jobID.String(), r.RowNumber, r.Identifier, r.Reason); err != nil {
				return fmt.Errorf("insert skipped row %d: %w", r.RowNumber, err)
			}
		}
		return nil
	})
}

// ListSkippedRows returns a job's skipped rows ordered by row number.
func (s *ImportSkippedRowStore) ListSkippedRows(ctx context.Context, tenantID, jobID domain.ID) ([]importDomain.SkippedRow, error) {
	var out []importDomain.SkippedRow
	err := database.RunInTenantTx(ctx, s.pool, tenantID.String(), "", func(ctx context.Context, tx pgx.Tx) error {
		const q = `
			SELECT row_number, identifier, reason
			FROM import.import_skipped_rows
			WHERE job_id = $1
			ORDER BY row_number ASC`
		rowsRes, err := tx.Query(ctx, q, jobID.String())
		if err != nil {
			return fmt.Errorf("query skipped rows: %w", err)
		}
		defer rowsRes.Close()
		for rowsRes.Next() {
			var r importDomain.SkippedRow
			if err := rowsRes.Scan(&r.RowNumber, &r.Identifier, &r.Reason); err != nil {
				return fmt.Errorf("scan skipped row: %w", err)
			}
			out = append(out, r)
		}
		return rowsRes.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
