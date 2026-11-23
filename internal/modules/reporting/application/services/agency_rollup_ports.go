package services

import (
	"context"

	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// ReportExecutionStore is the driver-free persistence port for agency-rollup
// report executions, shared by AgencyRollupService (submit/poll/list) and the
// async AgencyRollupEventHandler (worker). The production implementation is
// repositories.PgxReportExecutionStore. reporting.report_executions has RLS
// disabled, so queries are tenant-scoped by explicit predicate, not a GUC.
type ReportExecutionStore interface {
	// CountInFlight returns the number of pending/running jobs for the tenant.
	CountInFlight(ctx context.Context, tenantID domain.ID) (int64, error)
	// Create inserts a new (pending) execution row.
	Create(ctx context.Context, exec *reportingDomain.ReportExecution) error
	// GetByID fetches an execution scoped to its tenant. Returns ErrJobNotFound
	// when no row matches.
	GetByID(ctx context.Context, jobID, tenantID domain.ID) (*reportingDomain.ReportExecution, error)
	// List returns a page of executions for a tenant (optionally filtered to a
	// submitter), newest first, plus the total count.
	List(ctx context.Context, tenantID domain.ID, submittedByUserID *domain.ID, limit, offset int) ([]*reportingDomain.ReportExecution, int64, error)
	// ClaimRunning atomically transitions a pending job to running. Returns true
	// when this caller won the claim.
	ClaimRunning(ctx context.Context, jobID, tenantID domain.ID) (bool, error)
	// MarkCompleted persists the terminal success state (status, completed_at,
	// duration, and the result columns the ResultWriter populated on exec).
	MarkCompleted(ctx context.Context, exec *reportingDomain.ReportExecution) error
	// MarkFailed persists the terminal failure state on exec (status,
	// error_message, completed_at).
	MarkFailed(ctx context.Context, exec *reportingDomain.ReportExecution) error
	// MarkFailedByID is the targeted (no-struct) failure update used by background
	// goroutines that only hold the ids.
	MarkFailedByID(ctx context.Context, jobID, tenantID domain.ID, errMsg string) error
	// RecordFirstDownload performs the one-shot conditional UPDATE
	// (first_downloaded_at IS NULL) and returns rows affected (1 = first fetch).
	RecordFirstDownload(ctx context.Context, jobID, tenantID domain.ID) (int64, error)
	// IncrementDownloadCount bumps download_count and stamps first_downloaded_at
	// on the first call (non-one-shot; for storage-backed results).
	IncrementDownloadCount(ctx context.Context, jobID, tenantID domain.ID) error
	// ResetDownloadMark clears first_downloaded_at and decrements download_count
	// (best-effort compensation for a failed mid-flight result request).
	ResetDownloadMark(ctx context.Context, jobID, tenantID domain.ID) error
	// Delete hard-deletes an execution scoped to its tenant; returns rows affected.
	Delete(ctx context.Context, jobID, tenantID domain.ID) (int64, error)
}

// RLSAggregationRunner runs fn inside a tenant-scoped RLS context so the
// aggregators' RLS-protected reads (rental.*, financial.*, owner.*) see
// app.current_tenant_id. The production implementation
// (repositories.GormRLSAggregationRunner) wraps database.RunInBackgroundRLSContext;
// keeping it behind this port lets the service/handler stay driver-free.
type RLSAggregationRunner interface {
	Run(ctx context.Context, tenantID string, fn func(ctx context.Context) error) error
}
