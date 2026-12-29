package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// receipt_lookup_worker.go — the background reading of a DGI receipt from its QR link (property tax redesign P0.4d,
// section 8). One job per receipt: it fetches the official PDF, reads it and settles the receipt. A failure that may
// pass (the DGI's site down, a timeout) is tried again, three attempts in all over about an hour; then, or at once for
// a failure that cannot pass, the receipt waits for the agency to complete it.

// ReceiptLookupQueue is the River queue of the lookups, apart from the other tax jobs: a slow site must not hold
// the daily checks.
const ReceiptLookupQueue = "tax_receipts"

// ReceiptLookupMaxAttempts is how many times a lookup is tried.
const ReceiptLookupMaxAttempts = 3

// receiptLookupRetryDelays are the waits after the first and the second failed attempt: about an hour in all.
var receiptLookupRetryDelays = []time.Duration{10 * time.Minute, 50 * time.Minute}

const receiptLookupTimeout = 90 * time.Second

// ReceiptLookupJobArgs identifies the receipt to read.
type ReceiptLookupJobArgs struct {
	TenantID  string `json:"tenant_id"`
	ReceiptID string `json:"receipt_id" river:"unique"`
}

// Kind implements river.JobArgs.
func (ReceiptLookupJobArgs) Kind() string { return "tax_receipt_lookup" }

// ReceiptLookupRunner runs one attempt of a lookup (the lookup service).
type ReceiptLookupRunner interface {
	Process(ctx context.Context, tenantID, receiptID sharedDomain.ID, attempt, maxAttempts int) error
}

type receiptLookupWorker struct {
	river.WorkerDefaults[ReceiptLookupJobArgs]
	runner ReceiptLookupRunner
	logger *slog.Logger
}

func (w *receiptLookupWorker) Timeout(*river.Job[ReceiptLookupJobArgs]) time.Duration {
	return receiptLookupTimeout
}

// NextRetry waits 10 minutes after the first failed attempt and 50 after the second.
func (w *receiptLookupWorker) NextRetry(job *river.Job[ReceiptLookupJobArgs]) time.Time {
	i := job.Attempt - 1
	if i < 0 {
		i = 0
	}
	if i >= len(receiptLookupRetryDelays) {
		i = len(receiptLookupRetryDelays) - 1
	}
	return time.Now().Add(receiptLookupRetryDelays[i])
}

func (w *receiptLookupWorker) Work(ctx context.Context, job *river.Job[ReceiptLookupJobArgs]) error {
	tenantID, err := sharedDomain.ParseID(job.Args.TenantID)
	if err != nil {
		return river.JobCancel(err)
	}
	receiptID, err := sharedDomain.ParseID(job.Args.ReceiptID)
	if err != nil {
		return river.JobCancel(err)
	}
	tctx := database.ContextWithUserRole(database.ContextWithTenant(ctx, tenantID.String()), database.RoleAppUser)
	maxAttempts := job.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = ReceiptLookupMaxAttempts
	}
	err = w.runner.Process(tctx, tenantID, receiptID, job.Attempt, maxAttempts)
	if err != nil && w.logger != nil {
		// The error never carries the link: the fetcher redacts it.
		w.logger.Warn("receipt lookup attempt failed", "receipt_id", receiptID.String(), "attempt", job.Attempt, "error", err.Error())
	}
	return err
}

// ReceiptLookupJobConfig registers the lookup worker and its queue on the process's River host. Two workers: the
// fetches are spaced by the fetcher's own limit anyway.
func ReceiptLookupJobConfig(workers *river.Workers, runner ReceiptLookupRunner, logger *slog.Logger) *river.Config {
	if workers == nil { // standalone (tests); the process registers into the shared JobHost
		workers = river.NewWorkers()
	}
	river.AddWorker(workers, &receiptLookupWorker{runner: runner, logger: logger})
	return &river.Config{
		Schema:  "jobs",
		Logger:  logger,
		Queues:  map[string]river.QueueConfig{ReceiptLookupQueue: {MaxWorkers: 2}},
		Workers: workers,
	}
}

// ErrJobsNotRunning: the River client is not started, so no lookup can be queued.
var ErrJobsNotRunning = fmt.Errorf("receipt lookup: the job queue is not running")

// RiverReceiptQueue queues lookups on the process's River client.
type RiverReceiptQueue struct {
	client func() *river.Client[pgx.Tx]
}

// NewRiverReceiptQueue builds the queue; client is resolved per call (the host starts after the modules).
func NewRiverReceiptQueue(client func() *river.Client[pgx.Tx]) *RiverReceiptQueue {
	return &RiverReceiptQueue{client: client}
}

// EnqueueLookup records the lookup job of a receipt, in the caller's transaction when ctx carries one (the job
// then exists only if the receipt does). A receipt already queued is not queued twice.
func (q *RiverReceiptQueue) EnqueueLookup(ctx context.Context, tenantID, receiptID sharedDomain.ID) error {
	client := q.client()
	if client == nil {
		return ErrJobsNotRunning
	}
	args := ReceiptLookupJobArgs{TenantID: tenantID.String(), ReceiptID: receiptID.String()}
	opts := &river.InsertOpts{
		Queue:       ReceiptLookupQueue,
		MaxAttempts: ReceiptLookupMaxAttempts,
		UniqueOpts: river.UniqueOpts{
			ByArgs: true,
			ByState: []rivertype.JobState{
				rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
				rivertype.JobStateRetryable, rivertype.JobStateScheduled,
			},
		},
	}
	var err error
	if tx := database.PgxTxFromContext(ctx); tx != nil {
		_, err = client.InsertTx(ctx, tx, args, opts)
	} else {
		_, err = client.Insert(ctx, args, opts)
	}
	if err != nil {
		return fmt.Errorf("queue receipt lookup: %w", err)
	}
	return nil
}
