package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// fakeInvoiceOutstandingReader records whether it was consulted and returns a
// fixed amount — stands in for the financial invoice-outstanding port.
type fakeInvoiceOutstandingReader struct {
	amount       domain.Money
	called       bool
	batchCalled  int
	batchAmounts map[string]domain.Money
}

func (f *fakeInvoiceOutstandingReader) OutstandingForLease(_ context.Context, _, _ domain.ID) (domain.Money, error) {
	f.called = true
	return f.amount, nil
}

// OutstandingByLeases returns batchAmounts when set (per-lease overrides,
// keyed by lease ID string); otherwise every requested lease resolves to the
// fake's single fixed amount, matching OutstandingForLease's behaviour.
func (f *fakeInvoiceOutstandingReader) OutstandingByLeases(_ context.Context, _ domain.ID, leaseIDs []domain.ID) (map[string]domain.Money, error) {
	f.batchCalled++
	out := make(map[string]domain.Money, len(leaseIDs))
	for _, id := range leaseIDs {
		if f.batchAmounts != nil {
			if m, ok := f.batchAmounts[id.String()]; ok {
				out[id.String()] = m
				continue
			}
		}
		out[id.String()] = f.amount
	}
	return out, nil
}

func xof(amount int64) domain.Money { return domain.Money{Amount: amount, Currency: "XOF"} }

// The outstanding comes from the invoice ledger.
func TestLeaseArrears_UsesInvoiceReader(t *testing.T) {
	leaseID, tenantID := domain.NewID(), domain.NewID()
	leaseRepo := new(MockLeaseRepository)

	reader := &fakeInvoiceOutstandingReader{amount: xof(250_000)}
	resolver := NewLeaseArrearsResolver(leaseRepo).WithInvoiceReader(reader)

	got, err := resolver.OutstandingForLease(context.Background(), leaseID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(250_000), got.Amount)
	assert.True(t, reader.called)
}

// Without the invoice reader there is no source, so lookups fail.
func TestLeaseArrears_NoReader(t *testing.T) {
	resolver := NewLeaseArrearsResolver(new(MockLeaseRepository))
	_, err := resolver.OutstandingForLease(context.Background(), domain.NewID(), domain.NewID())
	require.ErrorIs(t, err, ErrLeasePaymentsUnavailable)
	_, err = resolver.OutstandingForLeases(context.Background(), domain.NewID(), []*rentalDomain.Lease{{}})
	require.ErrorIs(t, err, ErrLeasePaymentsUnavailable)
}

// The batched form resolves every lease in one reader call; a lease with no
// billed invoices is zero.
func TestLeaseArrears_Batched(t *testing.T) {
	a, b := &rentalDomain.Lease{}, &rentalDomain.Lease{}
	a.ID, b.ID = domain.NewID(), domain.NewID()
	reader := &fakeInvoiceOutstandingReader{batchAmounts: map[string]domain.Money{a.ID.String(): xof(10_000)}}
	resolver := NewLeaseArrearsResolver(new(MockLeaseRepository)).WithInvoiceReader(reader)

	got, err := resolver.OutstandingForLeases(context.Background(), domain.NewID(), []*rentalDomain.Lease{a, b, nil})
	require.NoError(t, err)
	assert.Equal(t, 1, reader.batchCalled)
	assert.Equal(t, int64(10_000), got[a.ID.String()].Amount)
	assert.Equal(t, int64(0), got[b.ID.String()].Amount)
}

