package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	reportingServices "maagi/internal/modules/reporting/application/services"
	reportingDomain "maagi/internal/modules/reporting/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PgxReportExecutionStore is the production services.ReportExecutionStore over
// reporting.report_executions (RLS disabled — queries are tenant-scoped by
// explicit predicate). Shared by AgencyRollupService and the async
// AgencyRollupEventHandler.
//
// Every query runs through withTenant → database.InTenantTx, which issues
// SET LOCAL ROLE app_user. The pilot pool logs in as maagi_app, which holds no
// direct grants on reporting.report_executions (only app_user does); without the
// role switch every query fails with "permission denied for table
// report_executions" (SQLSTATE 42501). This mirrors the sibling
// PgxKPISnapshotStore. The tenant GUC InTenantTx also sets is harmless here (the
// table's RLS is disabled; scoping is by explicit tenant_id predicate).
type PgxReportExecutionStore struct {
	pool *pgxpool.Pool
}

// NewPgxReportExecutionStore constructs the store over the pool.
func NewPgxReportExecutionStore(pool *pgxpool.Pool) *PgxReportExecutionStore {
	return &PgxReportExecutionStore{pool: pool}
}

// withTenant runs fn inside a tenant-scoped pgx tx (SET LOCAL ROLE app_user +
// tenant GUC). The role switch is the point — see the type doc.
func (s *PgxReportExecutionStore) withTenant(ctx context.Context, tenantID sharedDomain.ID, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return database.InTenantTx(ctx, s.pool, tenantID.String(), database.UserRoleFromContext(ctx), fn)
}

// execColumns is the full projection scanned by scanExecution, in order.
const execColumns = `
	id::text, created_at, updated_at, created_by::text, updated_by::text, tenant_id::text,
	report_id::text, executed_by::text, status, started_at, completed_at, duration,
	parameters, filters, result_data, result_count, result_size,
	output_format, output_path, output_url, error_message, error_details,
	query_time, process_time, export_time,
	report_type, granularity, format, submitted_by_user_id::text,
	first_downloaded_at, download_count, result_expires_at`

// rowScanner is satisfied by both pgx.Row and pgx.Rows.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanExecution(row rowScanner) (*reportingDomain.ReportExecution, error) {
	var (
		exec                                          reportingDomain.ReportExecution
		idStr, createdByStr, updatedByStr, tenantStr  string
		reportIDStr, submittedByStr                   *string
		executedByStr                                 string
		parameters, filters, resultData, errorDetails []byte
		status, outputFormat, outputPath, outputURL   string
		reportType, granularity, format               string
		errMsg                                        sql.NullString // error_message is nullable
		// These metric columns are nullable for not-yet-completed jobs; scan via
		// NullInt64 and coalesce to 0 so a pending/running row doesn't 500.
		durationN, resultCountN, resultSizeN  sql.NullInt64
		queryTimeN, processTimeN, exportTimeN sql.NullInt64
	)
	if err := row.Scan(
		&idStr, &exec.CreatedAt, &exec.UpdatedAt, &createdByStr, &updatedByStr, &tenantStr,
		&reportIDStr, &executedByStr, &status, &exec.StartedAt, &exec.CompletedAt, &durationN,
		&parameters, &filters, &resultData, &resultCountN, &resultSizeN,
		&outputFormat, &outputPath, &outputURL, &errMsg, &errorDetails,
		&queryTimeN, &processTimeN, &exportTimeN,
		&reportType, &granularity, &format, &submittedByStr,
		&exec.FirstDownloadedAt, &exec.DownloadCount, &exec.ResultExpiresAt,
	); err != nil {
		return nil, err
	}
	exec.Duration = durationN.Int64
	exec.ResultCount = resultCountN.Int64
	exec.ResultSize = resultSizeN.Int64
	exec.QueryTime = queryTimeN.Int64
	exec.ProcessTime = processTimeN.Int64
	exec.ExportTime = exportTimeN.Int64

	var err error
	if exec.ID, err = sharedDomain.ParseID(idStr); err != nil {
		return nil, err
	}
	if exec.CreatedBy, err = sharedDomain.ParseID(createdByStr); err != nil {
		return nil, err
	}
	if exec.UpdatedBy, err = sharedDomain.ParseID(updatedByStr); err != nil {
		return nil, err
	}
	if exec.TenantID, err = sharedDomain.ParseID(tenantStr); err != nil {
		return nil, err
	}
	if exec.ExecutedBy, err = sharedDomain.ParseID(executedByStr); err != nil {
		return nil, err
	}
	if reportIDStr != nil && *reportIDStr != "" {
		id, perr := sharedDomain.ParseID(*reportIDStr)
		if perr != nil {
			return nil, perr
		}
		exec.ReportID = &id
	}
	if submittedByStr != nil && *submittedByStr != "" {
		id, perr := sharedDomain.ParseID(*submittedByStr)
		if perr != nil {
			return nil, perr
		}
		exec.SubmittedByUserID = &id
	}

	exec.Status = reportingDomain.ExecutionStatus(status)
	exec.OutputFormat = reportingDomain.ExportFormat(outputFormat)
	exec.OutputPath = outputPath
	exec.OutputURL = outputURL
	exec.ErrorMessage = errMsg.String
	exec.ReportType = reportType
	exec.Granularity = granularity
	exec.Format = format
	exec.Parameters = json.RawMessage(parameters)
	exec.Filters = json.RawMessage(filters)
	exec.ResultData = json.RawMessage(resultData)
	exec.ErrorDetails = json.RawMessage(errorDetails)
	return &exec, nil
}

// CountInFlight returns the number of pending/running jobs for the tenant.
func (s *PgxReportExecutionStore) CountInFlight(ctx context.Context, tenantID sharedDomain.ID) (int64, error) {
	var count int64
	err := s.withTenant(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM reporting.report_executions
			WHERE tenant_id = $1::uuid AND status IN ('pending','running')`,
			tenantID.String()).Scan(&count)
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

// Create inserts a new (pending) execution row.
func (s *PgxReportExecutionStore) Create(ctx context.Context, exec *reportingDomain.ReportExecution) error {
	now := time.Now()
	if exec.CreatedAt.IsZero() {
		exec.CreatedAt = now
	}
	exec.UpdatedAt = now
	return s.withTenant(ctx, exec.TenantID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO reporting.report_executions
				(id, created_at, updated_at, created_by, updated_by, tenant_id, report_id,
				 executed_by, status, started_at, parameters, output_format,
				 report_type, granularity, format, submitted_by_user_id, download_count)
			VALUES ($1::uuid, $2, $3, $4::uuid, $5::uuid, $6::uuid, $7,
				$8::uuid, $9, $10, $11, $12,
				$13, $14, $15, $16, $17)`,
			exec.ID.String(), exec.CreatedAt, exec.UpdatedAt, exec.CreatedBy.String(),
			exec.UpdatedBy.String(), exec.TenantID.String(), idPtrToText(exec.ReportID),
			exec.ExecutedBy.String(), string(exec.Status), exec.StartedAt, jsonOrNil(exec.Parameters),
			string(exec.OutputFormat), exec.ReportType, exec.Granularity, exec.Format,
			idPtrToText(exec.SubmittedByUserID), exec.DownloadCount)
		return err
	})
}

// GetByID fetches an execution scoped to its tenant.
func (s *PgxReportExecutionStore) GetByID(ctx context.Context, jobID, tenantID sharedDomain.ID) (*reportingDomain.ReportExecution, error) {
	var exec *reportingDomain.ReportExecution
	err := s.withTenant(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		row := tx.QueryRow(ctx,
			`SELECT `+execColumns+` FROM reporting.report_executions WHERE id = $1::uuid AND tenant_id = $2::uuid`,
			jobID.String(), tenantID.String())
		var scanErr error
		exec, scanErr = scanExecution(row)
		return scanErr
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, reportingServices.ErrJobNotFound
		}
		return nil, err
	}
	return exec, nil
}

// List returns a page of executions for a tenant, newest first, plus total count.
func (s *PgxReportExecutionStore) List(ctx context.Context, tenantID sharedDomain.ID, submittedByUserID *sharedDomain.ID, limit, offset int) ([]*reportingDomain.ReportExecution, int64, error) {
	var submitted *string
	if submittedByUserID != nil {
		v := submittedByUserID.String()
		submitted = &v
	}

	var total int64
	var out []*reportingDomain.ReportExecution
	err := s.withTenant(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM reporting.report_executions
			WHERE tenant_id = $1::uuid AND ($2::uuid IS NULL OR submitted_by_user_id = $2::uuid)`,
			tenantID.String(), submitted).Scan(&total); err != nil {
			return err
		}

		rows, err := tx.Query(ctx,
			`SELECT `+execColumns+` FROM reporting.report_executions
			 WHERE tenant_id = $1::uuid AND ($2::uuid IS NULL OR submitted_by_user_id = $2::uuid)
			 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
			tenantID.String(), submitted, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			exec, scanErr := scanExecution(rows)
			if scanErr != nil {
				return scanErr
			}
			out = append(out, exec)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// ClaimRunning atomically transitions a pending job to running.
func (s *PgxReportExecutionStore) ClaimRunning(ctx context.Context, jobID, tenantID sharedDomain.ID) (bool, error) {
	var affected int64
	err := s.withTenant(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE reporting.report_executions
			SET status = 'running', updated_at = $1
			WHERE id = $2::uuid AND tenant_id = $3::uuid AND status = 'pending'`,
			time.Now(), jobID.String(), tenantID.String())
		if err != nil {
			return err
		}
		affected = tag.RowsAffected()
		return nil
	})
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

// MarkCompleted persists the terminal success state.
func (s *PgxReportExecutionStore) MarkCompleted(ctx context.Context, exec *reportingDomain.ReportExecution) error {
	return s.withTenant(ctx, exec.TenantID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE reporting.report_executions
			SET status = $1, completed_at = $2, duration = $3,
			    result_data = $4, result_count = $5, result_size = $6,
			    output_path = $7, output_url = $8, updated_at = $9
			WHERE id = $10::uuid AND tenant_id = $11::uuid`,
			string(exec.Status), exec.CompletedAt, exec.Duration,
			jsonOrNil(exec.ResultData), exec.ResultCount, exec.ResultSize,
			exec.OutputPath, exec.OutputURL, time.Now(), exec.ID.String(), exec.TenantID.String())
		return err
	})
}

// MarkFailed persists the terminal failure state on exec.
func (s *PgxReportExecutionStore) MarkFailed(ctx context.Context, exec *reportingDomain.ReportExecution) error {
	return s.withTenant(ctx, exec.TenantID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE reporting.report_executions
			SET status = $1, error_message = $2, completed_at = $3, updated_at = $4
			WHERE id = $5::uuid AND tenant_id = $6::uuid`,
			string(exec.Status), exec.ErrorMessage, exec.CompletedAt, time.Now(), exec.ID.String(), exec.TenantID.String())
		return err
	})
}

// MarkFailedByID is the targeted failure update used by background goroutines.
func (s *PgxReportExecutionStore) MarkFailedByID(ctx context.Context, jobID, tenantID sharedDomain.ID, errMsg string) error {
	now := time.Now()
	return s.withTenant(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE reporting.report_executions
			SET status = 'failed', error_message = $1, completed_at = $2, updated_at = $3
			WHERE id = $4::uuid AND tenant_id = $5::uuid`,
			errMsg, now, now, jobID.String(), tenantID.String())
		return err
	})
}

// RecordFirstDownload performs the one-shot conditional UPDATE and returns rows affected.
func (s *PgxReportExecutionStore) RecordFirstDownload(ctx context.Context, jobID, tenantID sharedDomain.ID) (int64, error) {
	now := time.Now()
	var affected int64
	err := s.withTenant(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE reporting.report_executions
			SET first_downloaded_at = $1, download_count = download_count + 1, updated_at = $2
			WHERE id = $3::uuid AND tenant_id = $4::uuid AND first_downloaded_at IS NULL`,
			now, now, jobID.String(), tenantID.String())
		if err != nil {
			return err
		}
		affected = tag.RowsAffected()
		return nil
	})
	if err != nil {
		return 0, err
	}
	return affected, nil
}

// IncrementDownloadCount bumps download_count and stamps first_downloaded_at once.
func (s *PgxReportExecutionStore) IncrementDownloadCount(ctx context.Context, jobID, tenantID sharedDomain.ID) error {
	now := time.Now()
	return s.withTenant(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE reporting.report_executions
			SET first_downloaded_at = COALESCE(first_downloaded_at, $1),
			    download_count = download_count + 1, updated_at = $2
			WHERE id = $3::uuid AND tenant_id = $4::uuid`,
			now, now, jobID.String(), tenantID.String())
		return err
	})
}

// ResetDownloadMark clears first_downloaded_at and decrements download_count.
func (s *PgxReportExecutionStore) ResetDownloadMark(ctx context.Context, jobID, tenantID sharedDomain.ID) error {
	return s.withTenant(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE reporting.report_executions
			SET first_downloaded_at = NULL,
			    download_count = GREATEST(download_count - 1, 0), updated_at = $1
			WHERE id = $2::uuid AND tenant_id = $3::uuid`,
			time.Now(), jobID.String(), tenantID.String())
		return err
	})
}

// Delete hard-deletes an execution scoped to its tenant; returns rows affected.
func (s *PgxReportExecutionStore) Delete(ctx context.Context, jobID, tenantID sharedDomain.ID) (int64, error) {
	var affected int64
	err := s.withTenant(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`DELETE FROM reporting.report_executions WHERE id = $1::uuid AND tenant_id = $2::uuid`,
			jobID.String(), tenantID.String())
		if err != nil {
			return err
		}
		affected = tag.RowsAffected()
		return nil
	})
	if err != nil {
		return 0, err
	}
	return affected, nil
}

// idPtrToText renders a *domain.ID as a *string (nil-safe) for nullable uuid args.
func idPtrToText(id *sharedDomain.ID) *string {
	if id == nil || id.IsEmpty() {
		return nil
	}
	v := id.String()
	return &v
}

// jsonOrNil renders a json.RawMessage as nil when empty so the column is NULL
// rather than an invalid empty-string jsonb.
func jsonOrNil(j json.RawMessage) any {
	if len(j) == 0 {
		return nil
	}
	return []byte(j)
}
