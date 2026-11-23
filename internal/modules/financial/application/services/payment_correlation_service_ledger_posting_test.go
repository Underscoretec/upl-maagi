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

// fakeLedgerAllocationPoster records PostPaymentForAllocation calls so tests
// can assert exactly which allocations were (or weren't) posted, without a
// real ledger/DB — the G4 payment-leg wiring inside CorrelatePayment is unit
// testable in isolation from InvoiceLedgerPoster's own DB-backed behaviour
// (covered separately by the integration tests).
type fakeLedgerAllocationPoster struct {
	calls        []fakeLedgerAllocationCall
	err          error
	overpayments []fakeOverpaymentCreditCall
	overpayErr   error
}

type fakeOverpaymentCreditCall struct {
	tenantID  sharedDomain.ID
	paymentID sharedDomain.ID
	credit    sharedDomain.Money
}

func (f *fakeLedgerAllocationPoster) PostOverpaymentCredit(_ context.Context, tenantID, _, paymentID sharedDomain.ID, credit sharedDomain.Money, _ time.Time) error {
	f.overpayments = append(f.overpayments, fakeOverpaymentCreditCall{
		tenantID: tenantID, paymentID: paymentID, credit: credit,
	})
	return f.overpayErr
}

type fakeLedgerAllocationCall struct {
	tenantID  sharedDomain.ID
	postedBy  sharedDomain.ID
	invoiceID sharedDomain.ID
	allocID   sharedDomain.ID
	amount    sharedDomain.Money
}

func (f *fakeLedgerAllocationPoster) PostPaymentForAllocation(_ context.Context, tenantID, postedBy sharedDomain.ID, invoice *domain.Invoice, alloc domain.PaymentAllocation) error {
	f.calls = append(f.calls, fakeLedgerAllocationCall{
		tenantID: tenantID, postedBy: postedBy, invoiceID: invoice.ID, allocID: alloc.ID, amount: alloc.Amount,
	})
	return f.err
}

// TestCorrelatePayment_LedgerNotWired_NoPostingAttempted is the pre-G4
// baseline: when SetLedgerPosting was never called, CorrelatePayment behaves
// exactly as before this feature existed (no ledger dependency at all).
func TestCorrelatePayment_LedgerNotWired_NoPostingAttempted(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	svc := newSvc(repo, &fakeAllocRepo{}, &fakeCreditPort{})

	_, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), At: time.Now().UTC(),
	})
	require.NoError(t, err) // must not panic/error just because s.ledger is nil
}

// TestCorrelatePayment_LedgerWired_PostsOncePerAllocation is the G4 wiring
// test: once SetLedgerPosting is called, every allocation produced by the
// correlation gets a matching PostPaymentForAllocation call, in the same
// order, with the correct invoice + allocation + tenant/actor.
func TestCorrelatePayment_LedgerWired_PostsOncePerAllocation(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	arrears := issuedInvoice(t, clientID, tenantID, by, 100_000)
	current := issuedInvoice(t, clientID, tenantID, by, 200_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{arrears, current}}
	svc := newSvc(repo, &fakeAllocRepo{}, &fakeCreditPort{})
	poster := &fakeLedgerAllocationPoster{}
	svc.SetLedgerPosting(poster)

	res, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(250_000), At: time.Now().UTC(),
	})
	require.NoError(t, err)
	require.Len(t, res.Allocations, 2, "spans both invoices")
	require.Len(t, poster.calls, 2, "one ledger post per allocation")

	assert.Equal(t, arrears.ID, poster.calls[0].invoiceID)
	assert.Equal(t, int64(100_000), poster.calls[0].amount.Amount)
	assert.Equal(t, current.ID, poster.calls[1].invoiceID)
	assert.Equal(t, int64(150_000), poster.calls[1].amount.Amount)
	for _, c := range poster.calls {
		assert.Equal(t, tenantID, c.tenantID)
		assert.Equal(t, by, c.postedBy)
	}
}

// TestCorrelatePayment_LedgerWired_PartialThenFurtherPayment covers the
// "partial then a further payment" case the G4 payment leg must support: two
// separate CorrelatePayment calls against the same invoice produce two
// distinct allocations, each independently posted.
func TestCorrelatePayment_LedgerWired_PartialThenFurtherPayment(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	svc := newSvc(repo, &fakeAllocRepo{}, &fakeCreditPort{})
	poster := &fakeLedgerAllocationPoster{}
	svc.SetLedgerPosting(poster)

	// First, partial payment.
	_, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(120_000), At: time.Now().UTC(),
	})
	require.NoError(t, err)
	assert.Equal(t, domain.InvoiceStatusPartial, inv.Status)
	require.Len(t, poster.calls, 1)
	assert.Equal(t, int64(120_000), poster.calls[0].amount.Amount)

	// repo.open still points at the same invoice pointer (mutated in place by
	// ApplySettlement), so the second FIFO pass sees its updated outstanding.
	repo.open = []*domain.Invoice{inv}

	// Then, the remaining balance.
	_, err = svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(80_000), At: time.Now().UTC(),
	})
	require.NoError(t, err)
	assert.Equal(t, domain.InvoiceStatusPaid, inv.Status)
	require.Len(t, poster.calls, 2, "second payment posts a second, distinct allocation")
	assert.Equal(t, int64(80_000), poster.calls[1].amount.Amount)
	assert.NotEqual(t, poster.calls[0].allocID, poster.calls[1].allocID, "each allocation gets its own idempotency key")
}

// TestCorrelatePayment_LedgerPostingFails_RollsBackWholeCorrelation asserts
// that a ledger-posting failure aborts the transaction rather than leaving an
// allocation persisted with no matching ledger entry (fakeOpenInvoiceRepo /
// fakeAllocRepo don't roll back themselves — this asserts the propagated
// error, which is what drives the real DB transaction's rollback).
func TestCorrelatePayment_LedgerPostingFails_RollsBackWholeCorrelation(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	svc := newSvc(repo, &fakeAllocRepo{}, &fakeCreditPort{})
	poster := &fakeLedgerAllocationPoster{err: errors.New("ledger post boom")}
	svc.SetLedgerPosting(poster)

	_, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(100_000), At: time.Now().UTC(),
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ledger post boom")
}

// TestCorrelatePayment_Overpayment_PostsCreditLegs asserts that when a payment
// exceeds the payer's open invoices, the leftover is both routed to renter
// credit (side table) AND mirrored onto the trust ledger via
// PostOverpaymentCredit (renter-credit-lifecycle.md, Option Y). The posted
// credit equals the overpayment and keys off the payment id.
func TestCorrelatePayment_Overpayment_PostsCreditLegs(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	paymentID := sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	credit := &fakeCreditPort{}
	svc := newSvc(repo, &fakeAllocRepo{}, credit)
	poster := &fakeLedgerAllocationPoster{}
	svc.SetLedgerPosting(poster)

	res, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: paymentID, TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(130_000), At: time.Now().UTC(),
	})
	require.NoError(t, err)
	assert.Equal(t, int64(30_000), res.Credit.Amount, "leftover routed to credit")

	require.Len(t, poster.overpayments, 1, "overpayment mirrored onto the ledger exactly once")
	assert.Equal(t, int64(30_000), poster.overpayments[0].credit.Amount)
	assert.Equal(t, paymentID, poster.overpayments[0].paymentID, "legs key off the payment id")
	assert.Equal(t, tenantID, poster.overpayments[0].tenantID)
}

// TestCorrelatePayment_ExactPayment_NoCreditLegs asserts that an exact payment
// (no overpayment) posts no credit legs.
func TestCorrelatePayment_ExactPayment_NoCreditLegs(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	svc := newSvc(repo, &fakeAllocRepo{}, &fakeCreditPort{})
	poster := &fakeLedgerAllocationPoster{}
	svc.SetLedgerPosting(poster)

	_, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(100_000), At: time.Now().UTC(),
	})
	require.NoError(t, err)
	assert.Empty(t, poster.overpayments, "no overpayment → no credit legs")
}

// fakeCreditDrawdown records settlement-time drawdown calls + their scope.
type fakeCreditDrawdown struct {
	calls []fakeDrawdownCall
}
type fakeDrawdownCall struct {
	clientID  sharedDomain.ID
	invoiceID *sharedDomain.ID
	leaseID   *sharedDomain.ID
}

func (f *fakeCreditDrawdown) ApplyAvailableCreditScoped(_ context.Context, _, clientID, _ sharedDomain.ID, _ time.Time, invoiceID, leaseID *sharedDomain.ID) ([]domain.CreditApplication, error) {
	f.calls = append(f.calls, fakeDrawdownCall{clientID: clientID, invoiceID: invoiceID, leaseID: leaseID})
	return nil, nil
}

// TestCorrelatePayment_DrawsDownCreditBeforeAllocation asserts the settlement-time
// settlement no longer draws credit down BEFORE cash allocation (reverted): doing
// so pre-settled the invoice from credit and suppressed the cash allocation /
// renter-AR payment leg. Even when a drawdown is wired, CorrelatePayment must NOT
// call it — credit is applied at invoice issue instead.
func TestCorrelatePayment_DoesNotDrawDownCreditAtSettlement(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	svc := newSvc(repo, &fakeAllocRepo{}, &fakeCreditPort{})
	draw := &fakeCreditDrawdown{}
	svc.SetCreditDrawdown(draw)

	_, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(100_000), At: time.Now().UTC(), LeaseID: &leaseID,
	})
	require.NoError(t, err)
	assert.Empty(t, draw.calls, "settlement must not draw credit down (would pre-empt the cash allocation)")
}

// TestCorrelatePayment_NoDrawdownWired_StillWorks: nil drawdown → unchanged flow.
func TestCorrelatePayment_NoDrawdownWired_StillWorks(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	svc := newSvc(repo, &fakeAllocRepo{}, &fakeCreditPort{})

	_, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(100_000), At: time.Now().UTC(),
	})
	require.NoError(t, err)
}
