package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
)

// These unit tests cover the guards in IssueForPayment that return BEFORE any
// write is attempted (mirrors renter_statement_issuer_test.go's shape): an
// unloadable/missing payment, a payment that hasn't settled yet, a tenant
// mismatch, and the write path being unwired. The atomic write itself
// (idempotency probe + gap-free number reservation + persist) requires a real
// pgx transaction (ReceiptNumberer.Next needs one) and is covered end-to-end by
// the sqlc_pilot receipt write integration test.

// receiptFakePaymentRepo overrides only GetByID (the sole method the issuer uses).
type receiptFakePaymentRepo struct {
	domain.PaymentRepository
	payment *domain.Payment
	err     error
}

func (f *receiptFakePaymentRepo) GetByID(context.Context, sharedDomain.ID) (*domain.Payment, error) {
	return f.payment, f.err
}

// receiptFakeInvoiceLookup overrides FindByID (the sole method the issuer uses).
type receiptFakeInvoiceLookup struct {
	invoice *domain.Invoice
	err     error
}

func (f receiptFakeInvoiceLookup) FindByID(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.Invoice, error) {
	return f.invoice, f.err
}

// receiptFakeWriter records whether the write path was ever reached — every
// guard test in this file asserts it is NOT called.
type receiptFakeWriter struct {
	findCalls   int
	createCalls int
	existing    *domain.Receipt
}

func (f *receiptFakeWriter) FindByPaymentIDCtx(context.Context, sharedDomain.ID) (*domain.Receipt, error) {
	f.findCalls++
	return f.existing, nil
}

func (f *receiptFakeWriter) Create(context.Context, *domain.Receipt) error {
	f.createCalls++
	return nil
}

func newTestReceiptIssuer(payment *domain.Payment, invoice *domain.Invoice, writer *receiptFakeWriter, wired bool) *ReceiptIssuer {
	numberer := NewReceiptNumberer().WithClientCodeResolver(fakeCodeResolver{code: "R-1"})
	issuer := NewReceiptIssuer(
		&receiptFakePaymentRepo{payment: payment},
		receiptFakeInvoiceLookup{invoice: invoice},
		numberer,
		nil,
	)
	if wired {
		issuer = issuer.WithSQLCPilot(fakeTxManager{}, writer)
	}
	return issuer
}

func testCompletedPayment(tenantID sharedDomain.ID) *domain.Payment {
	p := domain.NewPayment(
		sharedDomain.Money{Amount: 50000, Currency: "XOF"},
		"Payment for invoice INV-1",
		sharedDomain.NewID(), sharedDomain.NewID(),
		tenantID,
		domain.PaymentMethodWave, "wave", domain.PaymentTypeRent,
	)
	p.Status = domain.PaymentStatusCompleted
	return p
}

func TestReceiptIssuer_WritePathNotWired_NoIssue(t *testing.T) {
	tenantID := sharedDomain.NewID()
	payment := testCompletedPayment(tenantID)
	iss := newTestReceiptIssuer(payment, nil, nil, false) // no WithSQLCPilot call

	require.NoError(t, iss.IssueForPayment(context.Background(), payment.ID, tenantID),
		"write path not wired must skip before any write")
}

func TestReceiptIssuer_PaymentNotFound_NoIssue(t *testing.T) {
	tenantID := sharedDomain.NewID()
	writer := &receiptFakeWriter{}
	iss := newTestReceiptIssuer(nil, nil, writer, true)

	require.NoError(t, iss.IssueForPayment(context.Background(), sharedDomain.NewID(), tenantID))
	require.Equal(t, 0, writer.findCalls, "a missing payment must never reach the write path")
	require.Equal(t, 0, writer.createCalls)
}

func TestReceiptIssuer_PaymentNotCompleted_NoIssue(t *testing.T) {
	tenantID := sharedDomain.NewID()
	payment := testCompletedPayment(tenantID)
	payment.Status = domain.PaymentStatusPending
	writer := &receiptFakeWriter{}
	iss := newTestReceiptIssuer(payment, nil, writer, true)

	require.NoError(t, iss.IssueForPayment(context.Background(), payment.ID, tenantID))
	require.Equal(t, 0, writer.findCalls, "a not-yet-completed payment must never get a receipt")
	require.Equal(t, 0, writer.createCalls)
}

func TestReceiptIssuer_TenantMismatch_NoIssue(t *testing.T) {
	tenantID := sharedDomain.NewID()
	payment := testCompletedPayment(sharedDomain.NewID()) // different tenant
	writer := &receiptFakeWriter{}
	iss := newTestReceiptIssuer(payment, nil, writer, true)

	require.NoError(t, iss.IssueForPayment(context.Background(), payment.ID, tenantID))
	require.Equal(t, 0, writer.findCalls, "a tenant-mismatched payment must never reach the write path")
}

// TestReceiptIssuer_AlreadyIssued_Idempotent proves the in-tx probe short-
// circuits BEFORE Create — using fakeTxManager (which runs fn directly, no real
// pgx tx) is enough to exercise this guard since it sits before ReceiptNumberer.Next
// is ever called.
func TestReceiptIssuer_AlreadyIssued_Idempotent(t *testing.T) {
	tenantID := sharedDomain.NewID()
	payment := testCompletedPayment(tenantID)
	existing := &domain.Receipt{ReceiptNumber: "REC-R-1-2026-0001", PaymentID: payment.ID}
	writer := &receiptFakeWriter{existing: existing}
	iss := newTestReceiptIssuer(payment, nil, writer, true)

	err := iss.IssueForPayment(context.Background(), payment.ID, tenantID)
	require.NoError(t, err)
	require.Equal(t, 1, writer.findCalls, "the idempotency probe must run")
	require.Equal(t, 0, writer.createCalls, "an already-issued receipt must never be created twice")
}

type receiptFakeRenderer struct {
	calls  int
	source sharedDomain.ID
	docID  sharedDomain.ID
}

func (f *receiptFakeRenderer) GenerateReceiptDocument(_ context.Context, _, _, sourceID sharedDomain.ID) (sharedDomain.ID, error) {
	f.calls++
	f.source = sourceID
	return f.docID, nil
}

type receiptFakeDocWriter struct{ saved sharedDomain.ID }

func (f *receiptFakeDocWriter) SetDocumentID(_ context.Context, _, _, documentID sharedDomain.ID) error {
	f.saved = documentID
	return nil
}

// Online payments (portal, payment link) get their PDF rendered and saved at
// issuance; a lease-level payment renders from the payment itself. Payments the
// agency recorded wait for the first download.
func TestReceiptIssuer_OnlinePayment_SavesThePDF(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()

	for _, tc := range []struct {
		metadata string
		want     int
	}{
		{`{"channel":"payment_link","renter_id":"` + sharedDomain.NewID().String() + `"}`, 1},
		{`{"channel":"renter_portal"}`, 1},
		{`{}`, 0},
	} {
		payment := testCompletedPayment(tenantID)
		payment.ContractID = &leaseID
		payment.Metadata = sharedDomain.JSONRaw(tc.metadata)
		existing := &domain.Receipt{ReceiptNumber: "REC-R-1-2026-0001", PaymentID: payment.ID, LeaseID: &leaseID}
		renderer := &receiptFakeRenderer{docID: sharedDomain.NewID()}
		docs := &receiptFakeDocWriter{}
		iss := newTestReceiptIssuer(payment, nil, &receiptFakeWriter{existing: existing}, true).WithDocuments(renderer, docs)

		require.NoError(t, iss.IssueForPayment(context.Background(), payment.ID, tenantID))
		require.Equal(t, tc.want, renderer.calls, tc.metadata)
		if tc.want == 1 {
			require.Equal(t, payment.ID, renderer.source, "no invoice: render from the payment")
			require.Equal(t, renderer.docID, docs.saved, "the document id is saved on the receipt")
		}
	}
}

type receiptFakeQueue struct {
	reqs []documentrender.Request
	err  error
}

func (f *receiptFakeQueue) Enqueue(_ context.Context, reqs ...documentrender.Request) error {
	f.reqs = append(f.reqs, reqs...)
	return f.err
}

type receiptFakeDeliverer struct{ sent int }

func (f *receiptFakeDeliverer) DeliverReceipt(context.Context, sharedDomain.ID, *domain.Payment, *domain.Receipt) error {
	f.sent++
	return nil
}

func onlineReceiptFixture(t *testing.T, channel string) (*domain.Payment, *domain.Receipt, sharedDomain.ID) {
	t.Helper()
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	payment := testCompletedPayment(tenantID)
	payment.ContractID = &leaseID
	payment.Metadata = sharedDomain.JSONRaw(`{"channel":"` + channel + `","renter_id":"` + sharedDomain.NewID().String() + `"}`)
	receipt := &domain.Receipt{ReceiptNumber: "REC-R-1-2026-0001", PaymentID: payment.ID, LeaseID: &leaseID}
	return payment, receipt, tenantID
}

// With a render queue, an online payment's receipt PDF is queued, not rendered
// in the event handler.
func TestReceiptIssuer_WithRenderQueue_QueuesThePDF(t *testing.T) {
	payment, existing, tenantID := onlineReceiptFixture(t, "renter_portal")
	renderer := &receiptFakeRenderer{docID: sharedDomain.NewID()}
	queue := &receiptFakeQueue{}
	iss := newTestReceiptIssuer(payment, nil, &receiptFakeWriter{existing: existing}, true).
		WithDocuments(renderer, &receiptFakeDocWriter{}).WithRenderQueue(queue)

	require.NoError(t, iss.IssueForPayment(context.Background(), payment.ID, tenantID))
	require.Equal(t, 0, renderer.calls, "the PDF is rendered by the job, not here")
	require.Equal(t, []documentrender.Request{{
		Kind: documentrender.KindPaymentReceipt, TenantID: tenantID, EntityID: payment.ID,
		Label: "REC-R-1-2026-0001",
	}}, queue.reqs, "an already-issued receipt is not marked to be sent")
}

// When the render cannot be queued, the PDF is rendered now, as before.
func TestReceiptIssuer_QueueFailure_RendersNow(t *testing.T) {
	payment, existing, tenantID := onlineReceiptFixture(t, "renter_portal")
	renderer := &receiptFakeRenderer{docID: sharedDomain.NewID()}
	iss := newTestReceiptIssuer(payment, nil, &receiptFakeWriter{existing: existing}, true).
		WithDocuments(renderer, &receiptFakeDocWriter{}).WithRenderQueue(&receiptFakeQueue{err: errors.New("jobs not running")})

	require.NoError(t, iss.IssueForPayment(context.Background(), payment.ID, tenantID))
	require.Equal(t, 1, renderer.calls)
}

// The render job renders the PDF, then sends the receipt only when the job is
// marked to deliver.
func TestReceiptIssuer_RenderReceipt_RendersThenSends(t *testing.T) {
	for _, tc := range []struct {
		variant  string
		wantSent int
	}{{receiptDeliverVariant, 1}, {"", 0}} {
		payment, existing, tenantID := onlineReceiptFixture(t, "payment_link")
		renderer := &receiptFakeRenderer{docID: sharedDomain.NewID()}
		docs := &receiptFakeDocWriter{}
		deliverer := &receiptFakeDeliverer{}
		iss := newTestReceiptIssuer(payment, nil, &receiptFakeWriter{existing: existing}, true).WithDocuments(renderer, docs)
		iss.SetReceiptDelivery(deliverer)

		err := iss.RenderReceipt(context.Background(), documentrender.Request{
			Kind: documentrender.KindPaymentReceipt, TenantID: tenantID, EntityID: payment.ID, Variant: tc.variant,
		})
		require.NoError(t, err)
		require.Equal(t, 1, renderer.calls)
		require.Equal(t, renderer.docID, docs.saved)
		require.Equal(t, tc.wantSent, deliverer.sent, "variant %q", tc.variant)
	}
}

// A payment the agency recorded asking for the receipt gets its PDF queued at
// issuance, like an online payment; without the choice it waits for the first
// download.
func TestReceiptIssuer_AgencyRecordedPayment_QueuesThePDFWhenAsked(t *testing.T) {
	for _, tc := range []struct {
		metadata string
		queued   int
	}{{`{"generate_receipt":true}`, 1}, {`{}`, 0}} {
		payment, existing, tenantID := onlineReceiptFixture(t, "payment_link")
		payment.Metadata = sharedDomain.JSONRaw(tc.metadata)
		queue := &receiptFakeQueue{}
		iss := newTestReceiptIssuer(payment, nil, &receiptFakeWriter{existing: existing}, true).
			WithDocuments(&receiptFakeRenderer{docID: sharedDomain.NewID()}, &receiptFakeDocWriter{}).WithRenderQueue(queue)

		require.NoError(t, iss.IssueForPayment(context.Background(), payment.ID, tenantID))
		require.Len(t, queue.reqs, tc.queued, tc.metadata)
	}
}
