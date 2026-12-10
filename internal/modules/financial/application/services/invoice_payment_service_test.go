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

type fakePaymentCreator struct{ created []*domain.Payment }

func (f *fakePaymentCreator) Create(_ context.Context, p *domain.Payment) error {
	f.created = append(f.created, p)
	return nil
}
func (f *fakePaymentCreator) FindManualPaymentByReceiptRef(_ context.Context, _ sharedDomain.ID, ref string) (*domain.Payment, error) {
	if ref == "" {
		return nil, nil
	}
	for _, p := range f.created {
		if p.ExternalReference == ref {
			return p, nil
		}
	}
	return nil, nil
}

// fakeClearanceGate stages everything except cash (cheque/bank are async).
type fakeClearanceGate struct{}

func (fakeClearanceGate) IsAsyncClearanceEnabled() bool        { return true }
func (fakeClearanceGate) IsSynchronousMethod(code string) bool { return code == "cash" }

// TestRecordInvoicePayment_AlreadyCleared_BypassesChequeStaging proves the
// migration import's AlreadyCleared flag settles a cheque immediately (completed +
// correlated) even with the async-clearance gate on, while the same cheque WITHOUT
// the flag stages as pending-clearance and is not correlated. This is the fix for
// the legacy import leaving ~115M of historical cheque/bank payments unsettled in
// the live clearance queue.
func TestRecordInvoicePayment_AlreadyCleared_BypassesChequeStaging(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	// Without AlreadyCleared: a cheque stages (pending, not correlated).
	inv1 := issuedInvoice(t, clientID, tenantID, by, 200_000)
	open1 := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv1}}
	corr1 := NewPaymentCorrelationService(open1, &fakeAllocRepo{}, &fakeCreditPort{}, inlineTx{})
	svc1 := NewInvoicePaymentService(&fakePaymentCreator{}, corr1, inlineTx{}).
		WithClearanceGate(fakeClearanceGate{}, nil)
	staged, err := svc1.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), Method: "check", ReceiptRef: "R-stage", PaidAt: time.Now().UTC(), InvoiceID: &inv1.ID,
	})
	require.NoError(t, err)
	assert.True(t, staged.PendingClearance, "cheque without AlreadyCleared must stage")
	assert.Len(t, staged.Correlation.Allocations, 0, "staged payment is not correlated")
	assert.NotEqual(t, domain.InvoiceStatusPaid, inv1.Status, "invoice stays unpaid while staged")

	// With AlreadyCleared: the same cheque settles immediately.
	inv2 := issuedInvoice(t, clientID, tenantID, by, 150_000)
	open2 := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv2}}
	corr2 := NewPaymentCorrelationService(open2, &fakeAllocRepo{}, &fakeCreditPort{}, inlineTx{})
	pc2 := &fakePaymentCreator{}
	svc2 := NewInvoicePaymentService(pc2, corr2, inlineTx{}).WithClearanceGate(fakeClearanceGate{}, nil)
	cleared, err := svc2.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(150_000), Method: "check", ReceiptRef: "R-cleared", PaidAt: time.Now().UTC(),
		InvoiceID: &inv2.ID, AlreadyCleared: true,
	})
	require.NoError(t, err)
	assert.False(t, cleared.PendingClearance, "AlreadyCleared must NOT stage")
	require.Len(t, pc2.created, 1)
	assert.Equal(t, domain.PaymentStatusCompleted, pc2.created[0].Status)
	require.Len(t, cleared.Correlation.Allocations, 1, "AlreadyCleared cheque is correlated immediately")
	assert.Equal(t, domain.InvoiceStatusPaid, inv2.Status, "the invoice settles")
}

func TestRecordInvoicePayment_CreatesPaymentAndSettles(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	openRepo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	alloc := &fakeAllocRepo{}
	credit := &fakeCreditPort{}
	corr := NewPaymentCorrelationService(openRepo, alloc, credit, inlineTx{})
	pc := &fakePaymentCreator{}
	svc := NewInvoicePaymentService(pc, corr, inlineTx{})

	res, err := svc.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), Method: "cash", ReceiptRef: "R1", PaidAt: time.Now().UTC(),
	})
	require.NoError(t, err)

	// A completed payment was recorded.
	require.Len(t, pc.created, 1)
	assert.Equal(t, domain.PaymentStatusCompleted, pc.created[0].Status)
	assert.False(t, res.PaymentID.IsEmpty())
	assert.Equal(t, pc.created[0].ID, res.PaymentID)
	recorder, ok := pc.created[0].RecordedBy()
	assert.True(t, ok, "a payment entered by a user records who entered it")
	assert.Equal(t, by, recorder)

	// And correlated to the open invoice.
	require.Len(t, res.Correlation.Allocations, 1)
	assert.Equal(t, domain.InvoiceStatusPaid, inv.Status)
	assert.Equal(t, 0, credit.calls)
}

// TestRecordInvoicePayment_Idempotent_SameReceiptRef — IF-11 Phase A: recording
// the same receipt twice (re-import / double-submit) reuses the payment row and
// does not double-settle. No duplicate financial.payments, no duplicate
// allocation, no extra credit.
func TestRecordInvoicePayment_Idempotent_SameReceiptRef(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	openRepo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	alloc := &fakeAllocRepo{}
	credit := &fakeCreditPort{}
	corr := NewPaymentCorrelationService(openRepo, alloc, credit, inlineTx{})
	pc := &fakePaymentCreator{}
	svc := NewInvoicePaymentService(pc, corr, inlineTx{})

	in := RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), Method: "cash", ReceiptRef: "R-DUP", PaidAt: time.Now().UTC(),
	}

	res1, err := svc.RecordInvoicePayment(context.Background(), in)
	require.NoError(t, err)
	require.Len(t, pc.created, 1)
	assert.Equal(t, "R-DUP", pc.created[0].ExternalReference, "receipt stored on the payment row")

	// Re-run with the same receipt (re-import / double-submit).
	res2, err := svc.RecordInvoicePayment(context.Background(), in)
	require.NoError(t, err)
	assert.Len(t, pc.created, 1, "no duplicate payment row on the same receipt")
	assert.Equal(t, res1.PaymentID, res2.PaymentID, "reuses the existing payment")
	assert.Len(t, alloc.created, 1, "no duplicate allocation (correlation is idempotent)")
	assert.Equal(t, 0, credit.calls, "no extra credit")
}

// racePaymentCreator simulates losing the concurrency race: the app pre-check
// misses (find #1 nil), Create hits the partial-unique index, and the race
// re-read (find #2) returns the winner's payment.
type racePaymentCreator struct {
	winner    *domain.Payment
	findCalls int
}

func (r *racePaymentCreator) Create(context.Context, *domain.Payment) error {
	return fmt.Errorf(`persist payment: duplicate key value violates unique constraint "uq_payments_manual_receipt" (SQLSTATE 23505)`)
}
func (r *racePaymentCreator) FindManualPaymentByReceiptRef(_ context.Context, _ sharedDomain.ID, ref string) (*domain.Payment, error) {
	r.findCalls++
	if r.findCalls == 1 {
		return nil, nil // pre-check miss
	}
	return r.winner, nil // race re-read
}

// TestRecordInvoicePayment_Idempotent_UniqueViolationRace — when two settlements
// of the same receipt race past the app pre-check, the DB partial-unique index
// lets one win; the loser's Create violates it and the service returns the
// idempotent result (the winner's payment) instead of erroring.
func TestRecordInvoicePayment_Idempotent_UniqueViolationRace(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	openRepo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	corr := NewPaymentCorrelationService(openRepo, &fakeAllocRepo{}, &fakeCreditPort{}, inlineTx{})
	winner := domain.NewPayment(xof(200_000), "x", clientID, tenantID, tenantID, "cash", "manual", domain.PaymentTypeRent)
	pc := &racePaymentCreator{winner: winner}
	svc := NewInvoicePaymentService(pc, corr, inlineTx{})

	res, err := svc.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), Method: "cash", ReceiptRef: "R-RACE", PaidAt: time.Now().UTC(),
	})
	require.NoError(t, err, "a lost race resolves to the idempotent result, not an error")
	assert.Equal(t, winner.ID, res.PaymentID, "returns the winner's payment")
	assert.Equal(t, 2, pc.findCalls, "pre-check + race re-read")
}

// TestRecordUnlinkedPayment — records a financial.payments row flagged
// needs-reconciliation, with no allocation and no credit (IF-11 record+flag home).
func TestRecordUnlinkedPayment(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	openRepo := &fakeOpenInvoiceRepo{}
	alloc := &fakeAllocRepo{}
	credit := &fakeCreditPort{}
	corr := NewPaymentCorrelationService(openRepo, alloc, credit, inlineTx{})
	pc := &fakePaymentCreator{}
	svc := NewInvoicePaymentService(pc, corr, inlineTx{})

	id, err := svc.RecordUnlinkedPayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), Method: "cash", ReceiptRef: "R-UNL", PaidAt: time.Now().UTC(),
	}, "no invoice reference on payment row")
	require.NoError(t, err)
	assert.False(t, id.IsEmpty())
	require.Len(t, pc.created, 1, "a real financial.payments row is recorded (money kept)")
	assert.Equal(t, domain.PaymentStatusCompleted, pc.created[0].Status)
	assert.Contains(t, string(pc.created[0].Metadata), domain.MetadataKeyNeedsReconciliation, "flagged for reconciliation")
	assert.Empty(t, alloc.created, "no allocation for an unattributed payment")
	assert.Equal(t, 0, credit.calls, "no credit")

	// Idempotent: re-recording the same receipt reuses the row.
	id2, err := svc.RecordUnlinkedPayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), Method: "cash", ReceiptRef: "R-UNL", PaidAt: time.Now().UTC(),
	}, "no invoice reference on payment row")
	require.NoError(t, err)
	assert.Equal(t, id, id2, "same receipt reuses the flagged payment")
	assert.Len(t, pc.created, 1, "no duplicate unattributed payment")
}

// InvoiceID passes through to correlation for by-reference settlement (the
// invoice-native importer's path).
func TestRecordInvoicePayment_ByInvoiceID_PassesThrough(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	openRepo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	alloc := &fakeAllocRepo{}
	corr := NewPaymentCorrelationService(openRepo, alloc, &fakeCreditPort{}, inlineTx{})
	svc := NewInvoicePaymentService(&fakePaymentCreator{}, corr, inlineTx{})

	res, err := svc.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), Method: "cash", ReceiptRef: "R-REF", PaidAt: time.Now().UTC(),
		InvoiceID: &inv.ID,
	})
	require.NoError(t, err)
	require.Len(t, res.Correlation.Allocations, 1)
	assert.Equal(t, inv.ID, res.Correlation.Allocations[0].InvoiceID, "settled the referenced invoice")
	assert.Equal(t, domain.InvoiceStatusPaid, inv.Status)
}

func TestRecordInvoicePayment_OverpaymentToCredit(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	openRepo := &fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}
	alloc := &fakeAllocRepo{}
	credit := &fakeCreditPort{}
	corr := NewPaymentCorrelationService(openRepo, alloc, credit, inlineTx{})
	pc := &fakePaymentCreator{}
	svc := NewInvoicePaymentService(pc, corr, inlineTx{})

	res, err := svc.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(250_000), Method: "bank_transfer", PaidAt: time.Now().UTC(),
	})
	require.NoError(t, err)
	require.Len(t, pc.created, 1)
	assert.Equal(t, domain.InvoiceStatusPaid, inv.Status)
	assert.Equal(t, 1, credit.calls)
	assert.Equal(t, int64(50_000), credit.amount.Amount)
	assert.Equal(t, int64(50_000), res.Correlation.Credit.Amount)
}

func TestRecordInvoicePayment_NoOpenInvoicesBecomesCredit(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	openRepo := &fakeOpenInvoiceRepo{open: nil}
	alloc := &fakeAllocRepo{}
	credit := &fakeCreditPort{}
	corr := NewPaymentCorrelationService(openRepo, alloc, credit, inlineTx{})
	pc := &fakePaymentCreator{}
	svc := NewInvoicePaymentService(pc, corr, inlineTx{})

	res, err := svc.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(75_000), Method: "cash", PaidAt: time.Now().UTC(),
	})
	require.NoError(t, err)
	require.Len(t, pc.created, 1)               // payment still recorded
	assert.Empty(t, res.Correlation.Allocations) // nothing to settle
	assert.Equal(t, int64(75_000), res.Correlation.Credit.Amount)
}

// TestRecordInvoicePayment_Imported_HasNoRecorder — an imported payment is
// tagged as such and shows no "recorded by": the importing user did not take it.
func TestRecordInvoicePayment_Imported_HasNoRecorder(t *testing.T) {
	tenantID, clientID, by := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	inv := issuedInvoice(t, clientID, tenantID, by, 200_000)
	corr := NewPaymentCorrelationService(&fakeOpenInvoiceRepo{open: []*domain.Invoice{inv}}, &fakeAllocRepo{}, &fakeCreditPort{}, inlineTx{})
	pc := &fakePaymentCreator{}
	svc := NewInvoicePaymentService(pc, corr, inlineTx{})

	_, err := svc.RecordInvoicePayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(200_000), Method: "cash", ReceiptRef: "R-IMP", PaidAt: time.Now().UTC(),
		AlreadyCleared: true, Imported: true,
	})
	require.NoError(t, err)
	require.Len(t, pc.created, 1)
	assert.True(t, pc.created[0].IsImported())
	_, ok := pc.created[0].RecordedBy()
	assert.False(t, ok, "an imported payment shows no recorder")

	pcU := &fakePaymentCreator{}
	svcU := NewInvoicePaymentService(pcU, corr, inlineTx{})
	_, err = svcU.RecordUnlinkedPayment(context.Background(), RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: clientID, By: by,
		Amount: xof(1_000), Method: "cash", ReceiptRef: "R-IMP-UNL", Imported: true,
	}, "no invoice reference on payment row")
	require.NoError(t, err)
	require.Len(t, pcU.created, 1)
	assert.True(t, pcU.created[0].IsImported(), "an imported unattributed payment is tagged too")
}
