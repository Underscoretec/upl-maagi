package services

// F2b-A mechanism-A neutralization — PaymentBatchService.CreatePaymentBatch
// and ProcessPaymentBatch must refuse unconditionally. This service is
// unrouted (its HTTP handler is never registered — see the grep evidence
// cited on ErrPaymentBatchDeprecated), but the guard must still hold even if
// called directly (e.g. from a future handler, a test, or a background job),
// since it would otherwise bypass DisbursementService.Create's clearance
// gate entirely.

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

func TestPaymentBatchService_CreatePaymentBatch_AlwaysRefuses(t *testing.T) {
	// All dependencies nil: if the guard didn't short-circuit, any
	// nil-dereference (ownerRepo.List, tx.WithinTenantTx, etc.) would panic
	// the test instead of returning cleanly.
	svc := NewPaymentBatchService(nil, nil, NewMockLogger(), nil, nil, nil, nil)

	resp, err := svc.CreatePaymentBatch(context.Background(), CreatePaymentBatchRequest{
		Month:       1,
		Year:        2026,
		RequestedBy: sharedDomain.NewID(),
		TenantID:    sharedDomain.NewID(),
	})

	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrPaymentBatchDeprecated))
	assert.Nil(t, resp)
}

func TestPaymentBatchService_CreatePaymentBatch_DryRunStillRefuses(t *testing.T) {
	svc := NewPaymentBatchService(nil, nil, NewMockLogger(), nil, nil, nil, nil)

	_, err := svc.CreatePaymentBatch(context.Background(), CreatePaymentBatchRequest{
		Month:    2,
		Year:     2026,
		DryRun:   true,
		TenantID: sharedDomain.NewID(),
	})

	require.Error(t, err, "DryRun must not bypass the deprecation guard")
	assert.True(t, errors.Is(err, ErrPaymentBatchDeprecated))
}

func TestPaymentBatchService_ProcessPaymentBatch_AlwaysRefuses(t *testing.T) {
	svc := NewPaymentBatchService(nil, nil, NewMockLogger(), nil, nil, nil, nil)

	err := svc.ProcessPaymentBatch(context.Background(), sharedDomain.NewID())

	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrPaymentBatchDeprecated))
}
