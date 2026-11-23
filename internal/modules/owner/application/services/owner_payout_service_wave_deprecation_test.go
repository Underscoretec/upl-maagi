package services

// F2b-A mechanism-B deprecation — OwnerPayoutService.ProcessPaymentWave must
// refuse unconditionally (second layer of defense behind the handler's 410;
// see owner_financial_handler_wave_deprecation_test.go in the handlers_test
// package), regardless of request shape, and must never touch its
// (nil-here) financialRepo/ownerRepo/eventBus dependencies.

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

func TestOwnerPayoutService_ProcessPaymentWave_AlwaysRefuses(t *testing.T) {
	// All dependencies nil: if the guard didn't short-circuit, any of these
	// nil-dereferences would panic the test instead of returning cleanly.
	svc := NewOwnerPayoutService(nil, nil, nil, NewMockLogger())

	resp, err := svc.ProcessPaymentWave(context.Background(), ProcessPaymentWaveRequest{
		WaveNumber:  1,
		Month:       1,
		Year:        2026,
		TenantID:    sharedDomain.NewID(),
		ProcessedBy: sharedDomain.NewID(),
	})

	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrPaymentWaveProcessDeprecated))
	assert.Nil(t, resp)
}

func TestOwnerPayoutService_ProcessPaymentWave_DryRunStillRefuses(t *testing.T) {
	svc := NewOwnerPayoutService(nil, nil, nil, NewMockLogger())

	_, err := svc.ProcessPaymentWave(context.Background(), ProcessPaymentWaveRequest{
		WaveNumber: 2,
		Month:      3,
		Year:       2026,
		DryRun:     true,
		TenantID:   sharedDomain.NewID(),
	})

	require.Error(t, err, "DryRun must not bypass the deprecation guard")
	assert.True(t, errors.Is(err, ErrPaymentWaveProcessDeprecated))
}
