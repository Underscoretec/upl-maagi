package services

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---- fakes ----

type fakeOpenInvoiceRepo struct {
	open             []*domain.Invoice
	saved            []*domain.Invoice
	leaseScopedCalls int
	lastLeaseID      sharedDomain.ID
}

func (f *fakeOpenInvoiceRepo) FindOpenByClient(_ context.Context, _, _ sharedDomain.ID) ([]*domain.Invoice, error) {
	return f.open, nil
}
func (f *fakeOpenInvoiceRepo) FindOpenByClientAndLease(_ context.Context, _, _, leaseID sharedDomain.ID) ([]*domain.Invoice, error) {
	f.leaseScopedCalls++
	f.lastLeaseID = leaseID
	return f.open, nil
}

func (f *fakeOpenInvoiceRepo) FindByID(_ context.Context, _, id sharedDomain.ID) (*domain.Invoice, error) {
	for _, inv := range f.open {
		if inv.ID == id {
			return inv, nil
		}
	}
	return nil, nil
}
func (f *fakeOpenInvoiceRepo) Save(_ context.Context, inv *domain.Invoice) error {
	f.saved = append(f.saved, inv)
	return nil
}

type fakeAllocRepo struct{ created []domain.PaymentAllocation }

func (f *fakeAllocRepo) Create(context.Context, *domain.PaymentAllocation) error { return nil }
func (f *fakeAllocRepo) CreateBatch(_ context.Context, a []domain.PaymentAllocation) error {
	f.created = append(f.created, a...)
	return nil
}
func (f *fakeAllocRepo) FindByInvoice(context.Context, sharedDomain.ID) ([]domain.PaymentAllocation, error) {
	return nil, nil
}
func (f *fakeAllocRepo) FindByPayment(context.Context, sharedDomain.ID) ([]domain.PaymentAllocation, error) {
	return nil, nil
}
func (f *fakeAllocRepo) FindByReceiptRef(_ context.Context, _ sharedDomain.ID, ref string) ([]domain.PaymentAllocation, error) {
	if ref == "" {
		return nil, nil
	}
	var out []domain.PaymentAllocation
	for _, a := range f.created {
		if a.ReceiptRef == ref {
			out = append(out, a)
		}
	}
	return out, nil
}
func (f *fakeAllocRepo) SumByInvoice(context.Context, sharedDomain.ID) (sharedDomain.Money, error) {
	return sharedDomain.Money{}, nil
}

type fakeCreditPort struct {
	calls  int
	amount sharedDomain.Money
}

func (f *fakeCreditPort) AddCredit(_ context.Context, _, _ sharedDomain.ID, amount sharedDomain.Money, _ string, _ sharedDomain.ID) error {
	f.calls++
	f.amount = amount
	return nil
}

// inline transactor: runs fn directly (no DB).
type inlineTx struct{}

func (inlineTx) RunInTransaction(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

func issuedInvoice(t *testing.T, clientID, tenantID, by sharedDomain.ID, total int64) *domain.Invoice {
	t.Helper()
	inv := domain.NewInvoice(clientID, tenantID, by, "Jean Dupont", "Loyer",
		time.Now().UTC().Add(720*time.Hour), "XOF", domain.InvoiceTypeRental)
	require.NoError(t, inv.AddItem("Loyer", 1, sharedDomain.NewMoneyFromMinorUnits(total, "XOF"), 0))
	require.NoError(t, inv.Send(time.Now().UTC(), "", by))
	return inv
}

func newSvc(inv *fakeOpenInvoiceRepo, alloc *fakeAllocRepo, credit *fakeCreditPort) *PaymentCorrelationService {
	return NewPaymentCorrelationService(inv, alloc, credit, inlineTx{})
}

func xof(n int64) sharedDomain.Money { return sharedDomain.NewMoneyFromMinorUnits(n, "XOF") }

type fakeSettlementOutbox struct{ events []sharedDomain.DomainEvent }

func (f *fakeSettlementOutbox) SaveEventCtx(_ context.Context, e sharedDomain.DomainEvent) error {
	f.events = append(f.events, e)
	return nil
}

func (f *fakeSettlementOutbox) types() []string {
	out := make([]string, 0, len(f.events))
	for _, e := range f.events {
		out = append(out, e.GetEventType())
	}
	return out
}

// ---- tests ----

func TestCorrelatePayment_SettlesOneInvoice(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	alloc := &fakeAllocRepo{}
	credit := &fakeCreditPort{}
	svc := newSvc(repo, alloc, credit)

	res, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), At: time.Now().UTC(), Method: "mobile_money", ReceiptRef: "R-1",
	})
	require.NoError(t, err)
	require.Len(t, alloc.created, 1)
	assert.Equal(t, int64(200_000), alloc.created[0].Amount.Amount)
	assert.Equal(t, "mobile_money", alloc.created[0].Method)
	assert.Equal(t, "R-1", alloc.created[0].ReceiptRef)
	require.Len(t, repo.saved, 1)
	assert.Equal(t, domain.InvoiceStatusPaid, inv.Status)
	assert.Equal(t, int64(0), credit.amount.Amount)
	assert.Equal(t, 0, credit.calls)
	require.Len(t, res.SettledInvoiceIDs, 1)
	assert.Equal(t, inv.ID, res.SettledInvoiceIDs[0])
}

// TestCorrelatePayment_LeaseScoped_UsesLeaseOpenInvoices — pay-toward-account is
// per-lease: when LeaseID is set (and InvoiceID nil), the correlator must resolve
// the open-invoice set via the lease-scoped fetch, so settlement never spans the
// renter's other leases.
func TestCorrelatePayment_LeaseScoped_UsesLeaseOpenInvoices(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	svc := newSvc(repo, &fakeAllocRepo{}, &fakeCreditPort{})

	_, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(100_000), At: time.Now().UTC(), Method: "wave", ReceiptRef: "R-lease",
		LeaseID: &leaseID,
	})
	require.NoError(t, err)
	require.Equal(t, 1, repo.leaseScopedCalls, "must use the lease-scoped open-invoice fetch")
	require.Equal(t, leaseID, repo.lastLeaseID)
}

// TestCorrelatePayment_EmitsInvoicePaid_WhenOptedIn — the payment.completed
// settlement path opts in (EmitSettlementEvents=true), so a fully-settled
// invoice's invoice.paid event is flushed to the outbox in the same tx. This is
// what replaces the ledger handler's old MarkInvoicePaid emission.
func TestCorrelatePayment_EmitsInvoicePaid_WhenOptedIn(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	alloc := &fakeAllocRepo{}
	credit := &fakeCreditPort{}
	outbox := &fakeSettlementOutbox{}
	svc := newSvc(repo, alloc, credit)
	svc.SetSettlementEventOutbox(outbox)

	_, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), At: time.Now().UTC(), Method: "wave", ReceiptRef: "R-emit",
		EmitSettlementEvents: true,
	})
	require.NoError(t, err)
	assert.Contains(t, outbox.types(), "invoice.paid", "opted-in settlement must emit invoice.paid")
}

// TestCorrelatePayment_DoesNotEmit_WhenNotOptedIn — the bulk-import bridge (and
// any other caller) leaves EmitSettlementEvents false, so a re-import never
// re-fires invoice.paid even though the invoice settles.
func TestCorrelatePayment_DoesNotEmit_WhenNotOptedIn(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	alloc := &fakeAllocRepo{}
	credit := &fakeCreditPort{}
	outbox := &fakeSettlementOutbox{}
	svc := newSvc(repo, alloc, credit)
	svc.SetSettlementEventOutbox(outbox)

	res, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), At: time.Now().UTC(), Method: "wave", ReceiptRef: "R-noemit",
		// EmitSettlementEvents left false (default)
	})
	require.NoError(t, err)
	require.Len(t, res.SettledInvoiceIDs, 1) // invoice still settled
	assert.Empty(t, outbox.events, "import/non-opted-in callers must not emit invoice.paid")
}

// TestCorrelatePayment_Idempotent_SameReceiptRef — re-correlating a payment with
// the same receipt reference (re-import / double-submit) is a no-op: no new
// allocation, no re-settlement, no extra credit. This is the guard that will let
// IF-11 drop the import shadow row (proposal 18).
func TestCorrelatePayment_Idempotent_SameReceiptRef(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	alloc := &fakeAllocRepo{}
	credit := &fakeCreditPort{}
	svc := newSvc(repo, alloc, credit)

	in := CorrelatePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), At: time.Now().UTC(), Method: "mobile_money", ReceiptRef: "R-DUP",
	}

	// First correlation settles the invoice.
	in.PaymentID = sharedDomain.NewID()
	_, err := svc.CorrelatePayment(context.Background(), in)
	require.NoError(t, err)
	require.Len(t, alloc.created, 1)
	assert.Equal(t, domain.InvoiceStatusPaid, inv.Status)

	// Re-run with the SAME receipt ref (fresh PaymentID, as a re-import would).
	in.PaymentID = sharedDomain.NewID()
	res, err := svc.CorrelatePayment(context.Background(), in)
	require.NoError(t, err)
	assert.Len(t, alloc.created, 1, "no new allocation on re-run with the same receipt")
	assert.Equal(t, 0, credit.calls, "no overpayment credit added on the idempotent re-run")
	require.Len(t, res.Allocations, 1, "idempotent result reports the already-applied allocation")
	require.Len(t, res.TouchedInvoiceIDs, 1)
	assert.Equal(t, inv.ID, res.TouchedInvoiceIDs[0])
}

// raceAllocRepo simulates losing the concurrency race: the pre-check sees no
// existing allocation (find #1 empty), but CreateBatch hits the partial-unique
// index (the winner committed first), and the race re-read (find #2) returns the
// winner's allocation.
type raceAllocRepo struct {
	winner    []domain.PaymentAllocation
	findCalls int
}

func (r *raceAllocRepo) Create(context.Context, *domain.PaymentAllocation) error { return nil }
func (r *raceAllocRepo) CreateBatch(context.Context, []domain.PaymentAllocation) error {
	return fmt.Errorf(`duplicate key value violates unique constraint "uq_payment_allocations_receipt_invoice" (SQLSTATE 23505)`)
}
func (r *raceAllocRepo) FindByInvoice(context.Context, sharedDomain.ID) ([]domain.PaymentAllocation, error) {
	return nil, nil
}
func (r *raceAllocRepo) FindByPayment(context.Context, sharedDomain.ID) ([]domain.PaymentAllocation, error) {
	return nil, nil
}
func (r *raceAllocRepo) FindByReceiptRef(_ context.Context, _ sharedDomain.ID, _ string) ([]domain.PaymentAllocation, error) {
	r.findCalls++
	if r.findCalls == 1 {
		return nil, nil // pre-check: not yet visible
	}
	return r.winner, nil // race re-read: the winner committed
}
func (r *raceAllocRepo) SumByInvoice(context.Context, sharedDomain.ID) (sharedDomain.Money, error) {
	return sharedDomain.Money{}, nil
}

// TestCorrelatePayment_Idempotent_UniqueViolationRace — when two correlations of
// the same receipt race past the app pre-check, the DB partial-unique index lets
// one win; the loser's CreateBatch violates it and the service returns the
// idempotent no-op (re-reading the winner) instead of surfacing the error.
func TestCorrelatePayment_Idempotent_UniqueViolationRace(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	winnerAlloc := domain.PaymentAllocation{InvoiceID: inv.ID, ReceiptRef: "R-RACE", Amount: xof(200_000)}
	alloc := &raceAllocRepo{winner: []domain.PaymentAllocation{winnerAlloc}}
	credit := &fakeCreditPort{}
	svc := NewPaymentCorrelationService(repo, alloc, credit, inlineTx{})

	res, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), At: time.Now().UTC(), ReceiptRef: "R-RACE",
	})
	require.NoError(t, err, "a lost race must resolve to the idempotent no-op, not an error")
	require.Len(t, res.Allocations, 1)
	assert.Equal(t, inv.ID, res.Allocations[0].InvoiceID, "returns the winner's allocation")
	assert.Equal(t, "R-RACE", res.Allocations[0].ReceiptRef)
	assert.Equal(t, 0, credit.calls, "no credit added on the losing race path")
	assert.Equal(t, 2, alloc.findCalls, "pre-check + race re-read")
}

func TestCorrelatePayment_Partial(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	alloc := &fakeAllocRepo{}
	credit := &fakeCreditPort{}
	svc := newSvc(repo, alloc, credit)

	_, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(120_000), At: time.Now().UTC(),
	})
	require.NoError(t, err)
	require.Len(t, alloc.created, 1)
	assert.Equal(t, domain.InvoiceStatusPartial, inv.Status)
	assert.Equal(t, int64(80_000), inv.OutstandingAmount.Amount)
	assert.Equal(t, 0, credit.calls)
}

// Oldest-first: one payment settling arrears + current across two invoices.
func TestCorrelatePayment_SpansTwoInvoices(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	arrears := issuedInvoice(t, clientID, tenantID, by, 100_000)
	current := issuedInvoice(t, clientID, tenantID, by, 200_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{arrears, current}} // caller order = FIFO
	alloc := &fakeAllocRepo{}
	credit := &fakeCreditPort{}
	svc := newSvc(repo, alloc, credit)

	res, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(250_000), At: time.Now().UTC(),
	})
	require.NoError(t, err)
	require.Len(t, alloc.created, 2)
	assert.Equal(t, int64(100_000), alloc.created[0].Amount.Amount)
	assert.Equal(t, int64(150_000), alloc.created[1].Amount.Amount)
	assert.Equal(t, domain.InvoiceStatusPaid, arrears.Status)
	assert.Equal(t, domain.InvoiceStatusPartial, current.Status)
	require.Len(t, repo.saved, 2)
	assert.Len(t, res.SettledInvoiceIDs, 1) // only arrears fully settled
	assert.Equal(t, 0, credit.calls)
}

func TestCorrelatePayment_OverpaymentRoutesToCredit(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 100_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	alloc := &fakeAllocRepo{}
	credit := &fakeCreditPort{}
	svc := newSvc(repo, alloc, credit)

	res, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(150_000), At: time.Now().UTC(),
	})
	require.NoError(t, err)
	require.Len(t, alloc.created, 1)
	assert.Equal(t, int64(100_000), alloc.created[0].Amount.Amount)
	assert.Equal(t, domain.InvoiceStatusPaid, inv.Status)
	assert.Equal(t, 1, credit.calls)
	assert.Equal(t, int64(50_000), credit.amount.Amount)
	assert.Equal(t, int64(50_000), res.Credit.Amount)
}

// No open invoices -> the whole payment becomes credit.
func TestCorrelatePayment_NoOpenInvoicesAllCredit(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	repo := &fakeOpenInvoiceRepo{open: nil}
	alloc := &fakeAllocRepo{}
	credit := &fakeCreditPort{}
	svc := newSvc(repo, alloc, credit)

	res, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(75_000), At: time.Now().UTC(),
	})
	require.NoError(t, err)
	assert.Empty(t, alloc.created)
	assert.Empty(t, repo.saved)
	assert.Equal(t, 1, credit.calls)
	assert.Equal(t, int64(75_000), credit.amount.Amount)
	assert.Equal(t, int64(75_000), res.Credit.Amount)
}

func TestCorrelatePayment_ByInvoiceID_DirectAllocation(t *testing.T) {
	tenant, client, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	target := issuedInvoice(t, client, tenant, by, 200_000)
	// A second open invoice exists; by-reference correlation must ignore it.
	other := issuedInvoice(t, client, tenant, by, 999_000)
	repo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{other, target}}
	svc := newSvc(repo, &fakeAllocRepo{}, &fakeCreditPort{})

	id := target.ID
	res, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenant, ClientID: client, By: by,
		Amount: xof(200_000), At: time.Now().UTC(), InvoiceID: &id,
	})
	require.NoError(t, err)
	require.Len(t, res.Allocations, 1, "payment allocates only to the named invoice")
	assert.Equal(t, target.ID, res.Allocations[0].InvoiceID)
	assert.Contains(t, res.SettledInvoiceIDs, target.ID)
	assert.Equal(t, domain.InvoiceStatusPaid, target.Status)
	assert.NotEqual(t, domain.InvoiceStatusPaid, other.Status, "the other invoice is untouched")
}

func TestCorrelatePayment_ByInvoiceID_NotFound_HardError(t *testing.T) {
	tenant, client, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	repo := &fakeOpenInvoiceRepo{open: nil} // named invoice not present
	svc := newSvc(repo, &fakeAllocRepo{}, &fakeCreditPort{})

	missing := sharedDomain.NewID()
	_, err := svc.CorrelatePayment(context.Background(), CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenant, ClientID: client, By: by,
		Amount: xof(100_000), At: time.Now().UTC(), InvoiceID: &missing,
	})
	require.Error(t, err, "a named-but-missing invoice is a hard error (no FIFO fallback)")
	assert.Contains(t, err.Error(), "does not exist")
}
