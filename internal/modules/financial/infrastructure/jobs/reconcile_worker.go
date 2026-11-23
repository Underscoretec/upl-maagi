package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ReconcileJobArgs is the River job that runs one P0.3 import↔schedule
// reconciliation for a tenant (agency-admin-triggered via POST /invoices/reconcile).
// Args are strings because River serializes them to JSON.
type ReconcileJobArgs struct {
	RunID    string `json:"run_id"`    // financial.reconciliation_runs row to update
	TenantID string `json:"tenant_id"` // tenant to reconcile
	By       string `json:"by"`        // acting agency admin (ledger attribution)

	// Optional range for an imported agency (YYYY-MM each; see
	// financialSvc.ReconcileRange). Empty = fill every missing period up to now.
	From          string `json:"from,omitempty"`
	To            string `json:"to,omitempty"`
	BillingStarts string `json:"billing_starts,omitempty"`
}

// Range parses the optional range. A malformed month is an error (unrecoverable).
func (a ReconcileJobArgs) Range() (financialSvc.ReconcileRange, error) {
	var r financialSvc.ReconcileRange
	for _, f := range []struct {
		raw string
		dst *time.Time
	}{{a.From, &r.From}, {a.To, &r.To}, {a.BillingStarts, &r.BillingStarts}} {
		if f.raw == "" {
			continue
		}
		t, err := time.Parse("2006-01", f.raw)
		if err != nil {
			return r, fmt.Errorf("invalid month %q: %w", f.raw, err)
		}
		*f.dst = t
	}
	return r, nil
}

// Kind implements river.JobArgs.
func (ReconcileJobArgs) Kind() string { return "invoice_schedule_reconcile" }

// ReconcileWorker runs the reconciliation service and records the outcome on the
// run row. Idempotent: the service's backfill + drain are both idempotent, so a
// River retry re-runs safely. On failure it marks the run failed AND returns the
// error so River retries with backoff.
type ReconcileWorker struct {
	river.WorkerDefaults[ReconcileJobArgs]
	reconciler *financialSvc.InvoiceScheduleReconciliationService
	runs       financialDomain.ReconciliationRunRepository
	logger     *slog.Logger
}

// NewReconcileWorker wires the worker.
func NewReconcileWorker(
	reconciler *financialSvc.InvoiceScheduleReconciliationService,
	runs financialDomain.ReconciliationRunRepository,
	logger *slog.Logger,
) *ReconcileWorker {
	return &ReconcileWorker{reconciler: reconciler, runs: runs, logger: logger}
}

// reconcileJobTimeout bounds one reconciliation attempt. River's default (one
// minute) is far too short for an imported agency: the backfill and the credit
// drain over a few hundred leases take minutes, and a timed-out attempt is retried
// from the start (safe, both stages are idempotent, but the report then counts
// only the last attempt's work).
const reconcileJobTimeout = 30 * time.Minute

// Timeout implements river.Worker.
func (w *ReconcileWorker) Timeout(*river.Job[ReconcileJobArgs]) time.Duration {
	return reconcileJobTimeout
}

// Work runs the reconciliation. Each downstream port self-scopes to the tenant's
// RLS context (RunForTenant via its own runner, the drain via the TxManager, the
// run repo as app_user), so Work uses a plain background context.
func (w *ReconcileWorker) Work(ctx context.Context, job *river.Job[ReconcileJobArgs]) error {
	tenantID, err := sharedDomain.ParseID(job.Args.TenantID)
	if err != nil {
		return err // unrecoverable arg error; don't retry forever (River will discard after max attempts)
	}
	runID, err := sharedDomain.ParseID(job.Args.RunID)
	if err != nil {
		return err
	}
	var by sharedDomain.ID
	if job.Args.By != "" {
		by, _ = sharedDomain.ParseID(job.Args.By)
	}

	rng, err := job.Args.Range()
	if err != nil {
		_ = w.runs.MarkFailed(ctx, tenantID, runID, err.Error())
		return river.JobCancel(err) // a malformed range never succeeds on retry
	}

	report, rerr := w.reconciler.Reconcile(ctx, tenantID, by, rng)
	if rerr != nil {
		if merr := w.runs.MarkFailed(ctx, tenantID, runID, rerr.Error()); merr != nil && w.logger != nil {
			w.logger.Error("reconcile: mark-failed also failed", "run_id", runID.String(), "error", merr.Error())
		}
		return rerr // River retry/backoff
	}

	reportJSON, _ := json.Marshal(report)
	if merr := w.runs.MarkCompleted(ctx, tenantID, runID, reportJSON); merr != nil {
		return merr // retry: the work succeeded but the status write failed
	}
	if w.logger != nil {
		w.logger.Info("invoice schedule reconciliation completed",
			"tenant_id", tenantID.String(),
			"backfill_issued", report.BackfillIssued,
			"clients_drained", report.ClientsDrained,
			"credit_applications", report.CreditApplications,
			"drain_errored", report.DrainErrored,
		)
	}
	return nil
}
