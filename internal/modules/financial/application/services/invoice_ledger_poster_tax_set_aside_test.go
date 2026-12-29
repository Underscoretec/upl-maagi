package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeTaxCalculator struct {
	decision  *TaxSetAsideDecision
	err       error
	requests  []TaxSetAsideRequest
	recorded  []*sharedDomain.ID
	recordErr error
}

func (f *fakeTaxCalculator) CalculateTaxSetAside(_ context.Context, req TaxSetAsideRequest) (*TaxSetAsideDecision, error) {
	f.requests = append(f.requests, req)
	return f.decision, f.err
}

func (f *fakeTaxCalculator) RecordTaxSetAside(_ context.Context, _ *TaxSetAsideDecision, tx *sharedDomain.ID) error {
	f.recorded = append(f.recorded, tx)
	return f.recordErr
}

type fakeReservePoster struct {
	moves    []TaxReserveMovement
	err      error
	reserved int64
}

func (f *fakeReservePoster) SetAside(_ context.Context, m TaxReserveMovement) (*TaxReservePosting, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.moves = append(f.moves, m)
	return &TaxReservePosting{TransactionID: m.IdempotencyKey}, nil
}

func (f *fakeReservePoster) ReservedForAccount(context.Context, sharedDomain.ID, sharedDomain.ID) (sharedDomain.Money, error) {
	return sharedDomain.NewMoneyFromMinorUnits(f.reserved, "XOF"), nil
}

func taxSetAsideFixture(t *testing.T) (*InvoiceLedgerPoster, *recordingAdvanceRecoverer, *domain.Invoice, domain.PaymentAllocation, sharedDomain.ID, sharedDomain.ID) {
	t.Helper()
	tenantID, leaseID, propertyID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	renterRepo, ownerRepo, agencyRepo, ledgerRepo := newMockRenterAccountRepo(), newMockOwnerAccountRepo(), newMockAgencyAccountRepo(), newMockLedgerRepo()
	seedRenterAccountForInvoice(t, renterRepo, tenantID, leaseID, propertyID, ownerID, actorID)
	seedOwnerAccountWithRate(t, ownerRepo, tenantID, ownerID, actorID, 10.0)
	inv := seedRentOnlyInvoice(t, tenantID, leaseID, propertyID, actorID)
	poster := buildInvoiceLedgerPosterForUnitTest(t, renterRepo, ownerRepo, agencyRepo, ledgerRepo, func() bool { return true })
	rec := &recordingAdvanceRecoverer{}
	poster.SetAdvanceRecoverer(rec)
	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(850_000, "XOF"), time.Now().UTC())
	return poster, rec, inv, alloc, tenantID, actorID
}

func decisionOf(amount int64) *TaxSetAsideDecision {
	return &TaxSetAsideDecision{
		Amount: sharedDomain.NewMoneyFromMinorUnits(amount, "XOF"),
		PlanID: sharedDomain.NewID(), PlanVersionID: sharedDomain.NewID(), PlanVersionNumber: 3,
	}
}

func TestPostOwnerAgencyLegs_TaxSetAsideComesBeforeAdvanceRecovery(t *testing.T) {
	poster, rec, inv, alloc, tenantID, actorID := taxSetAsideFixture(t)
	calc := &fakeTaxCalculator{decision: decisionOf(50_000)}
	reserve := &fakeReservePoster{reserved: 120_000}
	poster.SetTaxSetAside(calc, reserve)

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	require.Len(t, calc.requests, 1)
	req := calc.requests[0]
	assert.Equal(t, int64(765_000), req.OwnerShare.Amount, "the owner share after commission")
	assert.Equal(t, int64(850_000), req.RentCollected.Amount, "the rent portion of the allocation")
	assert.Equal(t, int64(120_000), req.Reserved.Amount)
	assert.Equal(t, alloc.ID, req.AllocationID)

	require.Len(t, reserve.moves, 1)
	assert.Equal(t, int64(50_000), reserve.moves[0].Amount.Amount)
	assert.Equal(t, TaxSetAsideIdempotencyKey(alloc.ID), reserve.moves[0].IdempotencyKey, "keyed on the allocation")
	assert.Equal(t, 3, reserve.moves[0].PlanVersionNumber)
	require.Len(t, calc.recorded, 1)
	require.NotNil(t, calc.recorded[0])

	require.Len(t, rec.calls, 1)
	assert.Equal(t, int64(715_000), rec.calls[0].credited.Amount, "advances are recovered from what is left after the set-aside")

	// A redelivery posts and records nothing more.
	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)
	assert.Len(t, reserve.moves, 1)
	assert.Len(t, calc.recorded, 1)
}

func TestPostOwnerAgencyLegs_NoPlanLeavesTheOwnerShareAlone(t *testing.T) {
	poster, rec, inv, alloc, tenantID, actorID := taxSetAsideFixture(t)
	calc := &fakeTaxCalculator{}
	reserve := &fakeReservePoster{}
	poster.SetTaxSetAside(calc, reserve)

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	assert.Empty(t, reserve.moves)
	assert.Empty(t, calc.recorded)
	require.Len(t, rec.calls, 1)
	assert.Equal(t, int64(765_000), rec.calls[0].credited.Amount)
}

func TestPostOwnerAgencyLegs_ReplayedDecisionIsNotPostedAgain(t *testing.T) {
	poster, rec, inv, alloc, tenantID, actorID := taxSetAsideFixture(t)
	d := decisionOf(50_000)
	d.Replayed = true
	calc := &fakeTaxCalculator{decision: d}
	reserve := &fakeReservePoster{}
	poster.SetTaxSetAside(calc, reserve)

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	assert.Empty(t, reserve.moves)
	assert.Empty(t, calc.recorded)
	assert.Equal(t, int64(715_000), rec.calls[0].credited.Amount, "the recorded set-aside still comes off the recoverable share")
}

func TestPostOwnerAgencyLegs_ZeroDecisionRecordsTheGapOnly(t *testing.T) {
	poster, rec, inv, alloc, tenantID, actorID := taxSetAsideFixture(t)
	calc := &fakeTaxCalculator{decision: decisionOf(0)}
	reserve := &fakeReservePoster{}
	poster.SetTaxSetAside(calc, reserve)

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	assert.Empty(t, reserve.moves, "nothing to post")
	require.Len(t, calc.recorded, 1, "the outcome (and its gap) is recorded")
	assert.Nil(t, calc.recorded[0], "no ledger transaction")
	assert.Equal(t, int64(765_000), rec.calls[0].credited.Amount)
}

func TestPostOwnerAgencyLegs_FailedSetAsideNeverBlocksTheCollection(t *testing.T) {
	poster, rec, inv, alloc, tenantID, actorID := taxSetAsideFixture(t)
	calc := &fakeTaxCalculator{decision: decisionOf(50_000)}
	reserve := &fakeReservePoster{err: errors.New("ledger down")}
	poster.SetTaxSetAside(calc, reserve)

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	assert.Empty(t, calc.recorded, "nothing is recorded for money that was not posted")
	require.Len(t, rec.calls, 1)
	assert.Equal(t, int64(765_000), rec.calls[0].credited.Amount, "the owner share stays whole")
}

func TestPostOwnerAgencyLegs_LeaseInvoiceWithoutPropertySetsAsideForTheRenterAccountProperty(t *testing.T) {
	poster, _, inv, alloc, tenantID, actorID := taxSetAsideFixture(t)
	propertyID := *inv.PropertyID
	inv.PropertyID = nil // invoices generated from a lease carry no property
	calc := &fakeTaxCalculator{decision: decisionOf(50_000)}
	reserve := &fakeReservePoster{}
	poster.SetTaxSetAside(calc, reserve)

	poster.postOwnerAgencyLegsForAllocation(context.Background(), tenantID, actorID, inv, alloc)

	require.Len(t, calc.requests, 1)
	require.NotNil(t, calc.requests[0].PropertyID)
	assert.Equal(t, propertyID, *calc.requests[0].PropertyID, "the renter account's property")
	require.Len(t, reserve.moves, 1)
	require.NotNil(t, reserve.moves[0].PropertyID)
	assert.Equal(t, propertyID, *reserve.moves[0].PropertyID)
}
