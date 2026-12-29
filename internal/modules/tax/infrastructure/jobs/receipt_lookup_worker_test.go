package jobs

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

type fakeRunner struct {
	tenant, receipt sharedDomain.ID
	attempt, max    int
	err             error
	ctxTenant       string
	calls           int
}

func (f *fakeRunner) Process(ctx context.Context, tenantID, receiptID sharedDomain.ID, attempt, maxAttempts int) error {
	f.calls++
	f.tenant, f.receipt, f.attempt, f.max = tenantID, receiptID, attempt, maxAttempts
	f.ctxTenant = database.TenantFromContext(ctx)
	return f.err
}

func job(attempt int, args ReceiptLookupJobArgs) *river.Job[ReceiptLookupJobArgs] {
	return &river.Job[ReceiptLookupJobArgs]{JobRow: &rivertype.JobRow{Attempt: attempt, MaxAttempts: ReceiptLookupMaxAttempts}, Args: args}
}

func TestReceiptLookupWorkerRunsTheAttemptInTheTenant(t *testing.T) {
	runner := &fakeRunner{}
	w := &receiptLookupWorker{runner: runner}
	tenant, receipt := sharedDomain.NewID(), sharedDomain.NewID()
	require.NoError(t, w.Work(context.Background(), job(2, ReceiptLookupJobArgs{TenantID: tenant.String(), ReceiptID: receipt.String()})))
	assert.Equal(t, tenant, runner.tenant)
	assert.Equal(t, receipt, runner.receipt)
	assert.Equal(t, 2, runner.attempt)
	assert.Equal(t, 3, runner.max)
	assert.Equal(t, tenant.String(), runner.ctxTenant, "the attempt runs in the agency's tenant context")
}

func TestReceiptLookupWorkerReturnsTheErrorForRiverToRetry(t *testing.T) {
	boom := errors.New("the site is down")
	w := &receiptLookupWorker{runner: &fakeRunner{err: boom}}
	err := w.Work(context.Background(), job(1, ReceiptLookupJobArgs{TenantID: sharedDomain.NewID().String(), ReceiptID: sharedDomain.NewID().String()}))
	assert.ErrorIs(t, err, boom)
}

func TestReceiptLookupWorkerCancelsABadJob(t *testing.T) {
	runner := &fakeRunner{}
	w := &receiptLookupWorker{runner: runner}
	err := w.Work(context.Background(), job(1, ReceiptLookupJobArgs{TenantID: "nope", ReceiptID: "nope"}))
	var cancel *river.JobCancelError
	assert.True(t, errors.As(err, &cancel))
	assert.Zero(t, runner.calls)
}

func TestReceiptLookupRetriesOverAboutAnHour(t *testing.T) {
	w := &receiptLookupWorker{}
	assert.Equal(t, 3, ReceiptLookupMaxAttempts)
	var total time.Duration
	for attempt := 1; attempt < ReceiptLookupMaxAttempts; attempt++ {
		before := time.Now()
		next := w.NextRetry(job(attempt, ReceiptLookupJobArgs{}))
		total += next.Sub(before).Round(time.Minute)
	}
	assert.Equal(t, time.Hour, total, "10 minutes after the first failure, 50 after the second")
	assert.Equal(t, ReceiptLookupQueue, "tax_receipts")
	assert.Equal(t, "tax_receipt_lookup", ReceiptLookupJobArgs{}.Kind())
}

func TestReceiptLookupJobConfigRegistersTheQueue(t *testing.T) {
	workers := river.NewWorkers()
	cfg := ReceiptLookupJobConfig(workers, &fakeRunner{}, nil)
	assert.Contains(t, cfg.Queues, ReceiptLookupQueue)
	assert.Same(t, workers, cfg.Workers)
}

func TestQueueWithoutAClientFailsLoud(t *testing.T) {
	q := NewRiverReceiptQueue(func() *river.Client[pgx.Tx] { return nil })
	err := q.EnqueueLookup(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	assert.ErrorIs(t, err, ErrJobsNotRunning)
}
