package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

// --- fakes -------------------------------------------------------------

type avisFakeReader struct {
	refs []LatestInvoiceRef
	err  error
}

func (f avisFakeReader) LatestRecurringInvoicesForTenant(context.Context, sharedDomain.ID) ([]LatestInvoiceRef, error) {
	return f.refs, f.err
}

// avisFakeRenderer records every EnsureInvoicePDF call and optionally fails
// for specific invoice ids (to exercise the best-effort continue-on-error path).
type avisFakeRenderer struct {
	calls   []sharedDomain.ID
	failFor map[sharedDomain.ID]error
}

func (f *avisFakeRenderer) EnsureInvoicePDF(_ context.Context, invoiceID, _ sharedDomain.ID) error {
	f.calls = append(f.calls, invoiceID)
	if f.failFor != nil {
		if err, ok := f.failFor[invoiceID]; ok {
			return err
		}
	}
	return nil
}

// --- tests ---------------------------------------------------------------

func TestAvisEagerGeneration_FlagOff_NoOp(t *testing.T) {
	reader := avisFakeReader{refs: []LatestInvoiceRef{
		{LeaseID: sharedDomain.NewID(), InvoiceID: sharedDomain.NewID()},
	}}
	renderer := &avisFakeRenderer{}
	svc := NewAvisEagerGenerationService(reader, renderer, func() bool { return false }, nil)

	generated, err := svc.EnsureLatestAvisForTenant(context.Background(), sharedDomain.NewID())

	require.NoError(t, err)
	assert.Equal(t, 0, generated)
	assert.Empty(t, renderer.calls, "flag off must not read or render anything")
}

func TestAvisEagerGeneration_OnePerLease(t *testing.T) {
	lease1, lease2 := sharedDomain.NewID(), sharedDomain.NewID()
	inv1, inv2 := sharedDomain.NewID(), sharedDomain.NewID()
	reader := avisFakeReader{refs: []LatestInvoiceRef{
		{LeaseID: lease1, InvoiceID: inv1},
		{LeaseID: lease2, InvoiceID: inv2},
	}}
	renderer := &avisFakeRenderer{}
	svc := NewAvisEagerGenerationService(reader, renderer, func() bool { return true }, nil)

	generated, err := svc.EnsureLatestAvisForTenant(context.Background(), sharedDomain.NewID())

	require.NoError(t, err)
	assert.Equal(t, 2, generated, "one successful EnsureInvoicePDF call per lease")
	assert.ElementsMatch(t, []sharedDomain.ID{inv1, inv2}, renderer.calls)
}

func TestAvisEagerGeneration_NoLeases_NoOp(t *testing.T) {
	reader := avisFakeReader{refs: nil}
	renderer := &avisFakeRenderer{}
	svc := NewAvisEagerGenerationService(reader, renderer, func() bool { return true }, nil)

	generated, err := svc.EnsureLatestAvisForTenant(context.Background(), sharedDomain.NewID())

	require.NoError(t, err)
	assert.Equal(t, 0, generated)
	assert.Empty(t, renderer.calls)
}

func TestAvisEagerGeneration_BestEffort_ContinuesPastPerLeaseError(t *testing.T) {
	lease1, lease2, lease3 := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv1, inv2, inv3 := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	reader := avisFakeReader{refs: []LatestInvoiceRef{
		{LeaseID: lease1, InvoiceID: inv1},
		{LeaseID: lease2, InvoiceID: inv2},
		{LeaseID: lease3, InvoiceID: inv3},
	}}
	renderer := &avisFakeRenderer{failFor: map[sharedDomain.ID]error{inv2: errors.New("render boom")}}
	svc := NewAvisEagerGenerationService(reader, renderer, func() bool { return true }, nil)

	generated, err := svc.EnsureLatestAvisForTenant(context.Background(), sharedDomain.NewID())

	require.NoError(t, err, "a per-lease render failure must not fail the batch")
	assert.Equal(t, 2, generated, "the two successful leases still count")
	assert.Len(t, renderer.calls, 3, "the failing lease is attempted, then the batch continues")
}

func TestAvisEagerGeneration_ReadError_Propagates(t *testing.T) {
	reader := avisFakeReader{err: errors.New("db unavailable")}
	renderer := &avisFakeRenderer{}
	svc := NewAvisEagerGenerationService(reader, renderer, func() bool { return true }, nil)

	generated, err := svc.EnsureLatestAvisForTenant(context.Background(), sharedDomain.NewID())

	require.Error(t, err, "a failure to list candidate invoices must surface")
	assert.Equal(t, 0, generated)
	assert.Empty(t, renderer.calls)
}

func TestAvisEagerGeneration_NilReaderOrRenderer_NoOp(t *testing.T) {
	renderer := &avisFakeRenderer{}
	svc := NewAvisEagerGenerationService(nil, renderer, func() bool { return true }, nil)

	generated, err := svc.EnsureLatestAvisForTenant(context.Background(), sharedDomain.NewID())

	require.NoError(t, err)
	assert.Equal(t, 0, generated)
	assert.Empty(t, renderer.calls)
}
