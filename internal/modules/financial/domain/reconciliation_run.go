package domain

import (
	"context"
	"encoding/json"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ReconciliationRunStatus is the lifecycle of an import↔schedule reconciliation run.
type ReconciliationRunStatus string

const (
	ReconciliationRunRunning   ReconciliationRunStatus = "running"
	ReconciliationRunCompleted ReconciliationRunStatus = "completed"
	ReconciliationRunFailed    ReconciliationRunStatus = "failed"
)

// ReconciliationRun records one P0.3 reconciliation (backfill + prepaid drain)
// for a tenant: its status, the resulting report, and timing. Persisted in
// financial.reconciliation_runs so the agency can poll progress + see history.
type ReconciliationRun struct {
	ID          sharedDomain.ID
	TenantID    sharedDomain.ID
	Status      ReconciliationRunStatus
	Report      json.RawMessage // marshalled ReconciliationReport (nil until completed)
	Error       string
	StartedAt   time.Time
	CompletedAt *time.Time
	CreatedBy   *sharedDomain.ID
	CreatedAt   time.Time
}

// ReconciliationRunRepository persists reconciliation runs (tenant-isolated RLS).
type ReconciliationRunRepository interface {
	// Create inserts a new run (typically status=running).
	Create(ctx context.Context, run *ReconciliationRun) error
	// GetByID returns the run, or (nil, nil) when not found for the tenant.
	GetByID(ctx context.Context, tenantID, id sharedDomain.ID) (*ReconciliationRun, error)
	// MarkCompleted sets status=completed + stores the report + completed_at.
	MarkCompleted(ctx context.Context, tenantID, id sharedDomain.ID, report json.RawMessage) error
	// MarkFailed sets status=failed + stores the error message + completed_at.
	MarkFailed(ctx context.Context, tenantID, id sharedDomain.ID, errMsg string) error
}
