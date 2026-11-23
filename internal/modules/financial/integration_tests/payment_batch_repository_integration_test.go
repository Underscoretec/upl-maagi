//go:build integration

package integration_tests

// Real-PG coverage for *repositories.PaymentBatchRepository (the pgx repo behind
// the now-driver-free PaymentBatchService). Validates the read + write SQL —
// uuid ::text/::uuid casts, the requeue UPDATE + RowsAffected, the COALESCE
// completion update, and NotFound/tenant scoping — that the fake-repo service
// tests cannot exercise.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

func TestPaymentBatchRepository_Integration(t *testing.T) {
	ctx := context.Background()
	repo := financialRepos.NewPaymentBatchRepository(sharedPilotPool)

	tenantID := sharedDomain.NewID()
	batchID := sharedDomain.NewID()

	// Seed a running batch: 5 rows total, 3 succeeded + 2 failed.
	_, err := sharedPilotPool.Exec(ctx,
		`INSERT INTO financial.payment_batches (id, tenant_id, status, total_rows, succeeded_rows, failed_rows)
		 VALUES ($1::uuid, $2::uuid, 'running', 5, 3, 2)`,
		batchID.String(), tenantID.String())
	require.NoError(t, err)
	t.Cleanup(func() {
		// ON DELETE CASCADE removes the rows.
		_, _ = sharedPilotPool.Exec(context.Background(),
			`DELETE FROM financial.payment_batches WHERE id = $1::uuid`, batchID.String())
	})

	seedSucceeded := func() {
		_, e := sharedPilotPool.Exec(ctx,
			`INSERT INTO financial.payment_batch_rows
			   (batch_id, tenant_id, owner_id, owner_name, state, amount_amount, amount_currency)
			 VALUES ($1::uuid, $2::uuid, $3::uuid, 'Owner OK', 'succeeded', 100000, 'XOF')`,
			batchID.String(), tenantID.String(), sharedDomain.NewID().String())
		require.NoError(t, e)
	}
	seedFailed := func() {
		_, e := sharedPilotPool.Exec(ctx,
			`INSERT INTO financial.payment_batch_rows
			   (batch_id, tenant_id, owner_id, owner_name, state, error_code)
			 VALUES ($1::uuid, $2::uuid, $3::uuid, 'Owner ERR', 'failed', 'gateway_timeout')`,
			batchID.String(), tenantID.String(), sharedDomain.NewID().String())
		require.NoError(t, e)
	}
	for i := 0; i < 3; i++ {
		seedSucceeded()
	}
	for i := 0; i < 2; i++ {
		seedFailed()
	}

	// GetBatch round-trip.
	b, err := repo.GetBatch(ctx, tenantID, batchID.String())
	require.NoError(t, err)
	assert.Equal(t, batchID.String(), b.ID)
	assert.Equal(t, tenantID.String(), b.TenantID)
	assert.Equal(t, financialServices.BatchStatusRunning, b.Status)
	assert.Equal(t, 2, b.FailedRows)

	// GetRows (ordered) + money mapping.
	rows, err := repo.GetRows(ctx, tenantID, batchID.String())
	require.NoError(t, err)
	assert.Len(t, rows, 5)

	// Counts.
	failed, err := repo.CountRowsByState(ctx, tenantID, batchID.String(), financialServices.BatchRowStateFailed)
	require.NoError(t, err)
	assert.Equal(t, int64(2), failed)

	// Requeue failed → queued; RowsAffected == 2.
	affected, err := repo.RequeueFailedRows(ctx, tenantID, batchID.String())
	require.NoError(t, err)
	assert.Equal(t, int64(2), affected)

	failedAfter, _ := repo.CountRowsByState(ctx, tenantID, batchID.String(), financialServices.BatchRowStateFailed)
	assert.Equal(t, int64(0), failedAfter, "no failed rows after requeue")
	queuedAfter, _ := repo.CountRowsByState(ctx, tenantID, batchID.String(), financialServices.BatchRowStateQueued)
	assert.Equal(t, int64(2), queuedAfter, "requeued rows are now queued")
	succeeded, _ := repo.CountRowsByState(ctx, tenantID, batchID.String(), financialServices.BatchRowStateSucceeded)
	assert.Equal(t, int64(3), succeeded, "succeeded rows untouched")

	// UpdateBatchStatusAndFailedRows.
	require.NoError(t, repo.UpdateBatchStatusAndFailedRows(ctx, tenantID, batchID.String(), financialServices.BatchStatusRunning, 0))
	b, _ = repo.GetBatch(ctx, tenantID, batchID.String())
	assert.Equal(t, 0, b.FailedRows)

	// MarkBatchCompleted with remittance metadata (COALESCE path).
	method := "bank_transfer"
	ref := "TRF-1"
	require.NoError(t, repo.MarkBatchCompleted(ctx, tenantID, batchID.String(), time.Now().UTC(), &method, &ref))
	b, _ = repo.GetBatch(ctx, tenantID, batchID.String())
	assert.Equal(t, financialServices.BatchStatusCompleted, b.Status)
	require.NotNil(t, b.CompletedAt)
	require.NotNil(t, b.PaymentMethod)
	assert.Equal(t, "bank_transfer", *b.PaymentMethod)
	require.NotNil(t, b.ExternalReference)
	assert.Equal(t, "TRF-1", *b.ExternalReference)

	// MarkBatchCompleted with nil metadata must NOT clobber existing (COALESCE).
	require.NoError(t, repo.MarkBatchCompleted(ctx, tenantID, batchID.String(), time.Now().UTC(), nil, nil))
	b, _ = repo.GetBatch(ctx, tenantID, batchID.String())
	require.NotNil(t, b.PaymentMethod)
	assert.Equal(t, "bank_transfer", *b.PaymentMethod, "nil payment_method must not clear the stored value")

	// UpdateStatementCounts.
	require.NoError(t, repo.UpdateStatementCounts(ctx, tenantID, batchID.String(), 2, 1))
	b, _ = repo.GetBatch(ctx, tenantID, batchID.String())
	assert.Equal(t, 2, b.StatementsGenerated)
	assert.Equal(t, 1, b.StatementsDelivered)

	// GetRowsByState(succeeded) == 3.
	succRows, err := repo.GetRowsByState(ctx, tenantID, batchID.String(), financialServices.BatchRowStateSucceeded)
	require.NoError(t, err)
	assert.Len(t, succRows, 3)

	// NotFound: unknown batch id.
	_, err = repo.GetBatch(ctx, tenantID, sharedDomain.NewID().String())
	assert.True(t, errors.Is(err, financialServices.ErrPaymentBatchNotFound), "unknown batch → ErrPaymentBatchNotFound")

	// Tenant isolation: another tenant cannot see this batch.
	_, err = repo.GetBatch(ctx, sharedDomain.NewID(), batchID.String())
	assert.True(t, errors.Is(err, financialServices.ErrPaymentBatchNotFound), "cross-tenant → ErrPaymentBatchNotFound")
}
