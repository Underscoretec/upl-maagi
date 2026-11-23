package processors

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

type fakeCorrelator struct {
	last  financialServices.CorrelatePaymentInput
	calls int
	err   error
}

func (f *fakeCorrelator) CorrelatePayment(_ context.Context, in financialServices.CorrelatePaymentInput) (financialServices.CorrelatePaymentResult, error) {
	f.calls++
	f.last = in
	return financialServices.CorrelatePaymentResult{}, f.err
}

func bridgeInput(amount int64) InlineInvoiceInput {
	m := domain.NewMoneyFromMinorUnits(amount, "XOF")
	total := domain.NewMoneyFromMinorUnits(200000, "XOF")
	return InlineInvoiceInput{
		TenantID: domain.NewID(), By: domain.NewID(), ClientID: domain.NewID(),
		ClientName: "Renter", LegacyID: "FAC-2026-0002", Currency: "XOF",
		PaymentID: domain.NewID(), AmountPaid: m, At: time.Now().UTC(),
		IssueDate: time.Now().UTC(), DueDate: time.Now().UTC(), TotalAmount: &total,
	}
}

func TestBridge_Settle_UpsertsAndCorrelates(t *testing.T) {
	writer := &fakeInvoiceWriter{result: createdResult("INV-R-2026-0001")}
	corr := &fakeCorrelator{}
	b := NewInvoicePaymentBridge(writer, corr)

	in := bridgeInput(200000)
	invID, err := b.Settle(context.Background(), in)
	require.NoError(t, err)

	// Invoice upserted.
	require.Equal(t, 1, writer.calls)
	assert.Equal(t, "FAC-2026-0002", writer.lastSpec.LegacyID)
	assert.Equal(t, in.ClientID, writer.lastSpec.ClientID)
	assert.Equal(t, writer.result.Invoice.ID, invID)

	// Payment correlated to that invoice.
	require.Equal(t, 1, corr.calls)
	require.NotNil(t, corr.last.InvoiceID)
	assert.Equal(t, invID, *corr.last.InvoiceID, "payment correlated to the upserted invoice")
	assert.Equal(t, in.PaymentID, corr.last.PaymentID)
	assert.Equal(t, int64(200000), corr.last.Amount.Amount)
}

func TestBridge_Settle_ZeroAmount_NoCorrelate(t *testing.T) {
	writer := &fakeInvoiceWriter{result: createdResult("INV-1")}
	corr := &fakeCorrelator{}
	b := NewInvoicePaymentBridge(writer, corr)

	_, err := b.Settle(context.Background(), bridgeInput(0)) // overdue/pending row: nothing collected
	require.NoError(t, err)
	assert.Equal(t, 1, writer.calls, "invoice still created")
	assert.Equal(t, 0, corr.calls, "no payment to correlate")
}

func TestBridge_Settle_SkipWhenNoInvoice(t *testing.T) {
	writer := &fakeInvoiceWriter{result: financialServices.UpsertResult{}} // collision skip → nil invoice
	corr := &fakeCorrelator{}
	b := NewInvoicePaymentBridge(writer, corr)

	invID, err := b.Settle(context.Background(), bridgeInput(200000))
	require.NoError(t, err)
	assert.True(t, invID.IsEmpty())
	assert.Equal(t, 0, corr.calls, "nothing to correlate when creation was skipped")
}

func TestBridge_Settle_WriterError(t *testing.T) {
	writer := &fakeInvoiceWriter{err: errors.New("boom")}
	corr := &fakeCorrelator{}
	b := NewInvoicePaymentBridge(writer, corr)

	_, err := b.Settle(context.Background(), bridgeInput(200000))
	require.Error(t, err)
	assert.Equal(t, 0, corr.calls)
}

func TestBridge_WithOptions(t *testing.T) {
	writer := &fakeInvoiceWriter{result: createdResult("INV-1")}
	b := NewInvoicePaymentBridge(writer, &fakeCorrelator{}).
		WithOptions(financialServices.LegacyIDPreserve, financialServices.CollisionSuffix)
	_, err := b.Settle(context.Background(), bridgeInput(100000))
	require.NoError(t, err)
	assert.Equal(t, financialServices.LegacyIDPreserve, writer.lastOpts.IDMode)
	assert.Equal(t, financialServices.CollisionSuffix, writer.lastOpts.OnCollision)
}

// TestMaybeSettleInlineInvoice_StableRef — proposal 18 slice 3: an invoice-mode
// payment settling an invoice with no transaction_reference produces an un-keyed
// allocation (empty ReceiptRef → not dedupable by slices 1/2), so it is counted
// as not-re-import-safe. With a reference, the ref flows through and nothing is
// counted.
func TestMaybeSettleInlineInvoice_StableRef(t *testing.T) {
	ctx := context.Background()
	tenantID, userID := domain.NewID(), domain.NewID()
	fn, ln := "Jane", "Renter"
	renter := &rentalDomain.Renter{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, userID),
		FirstName:     &fn, LastName: &ln, Email: "jane@example.com",
	}
	lease := &rentalDomain.Lease{
		AggregateRoot: domain.NewAggregateRoot(domain.NewID(), tenantID, userID),
		BillingMode:   rentalDomain.BillingModeInvoice,
	}
	payment := &rentalDomain.RentPayment{AmountPaid: domain.NewMoneyFromMinorUnits(200000, "XOF")}
	baseRec := func() map[string]string {
		return map[string]string{
			"legacy_invoice_id": "FAC-1", "renter_code": "R-001",
			"invoice_total": "200000", "currency": "XOF",
		}
	}

	// No transaction_reference → un-keyed allocation, counted as not re-import-safe.
	corr := &fakeCorrelator{}
	p := &RenterPaymentImportProcessor{
		invoiceBridge: NewInvoicePaymentBridge(&fakeInvoiceWriter{result: createdResult("INV-1")}, corr),
		renterRepo:    &mockRenterRepo{renter: renter},
	}
	p.maybeSettleInlineInvoice(ctx, baseRec(), payment, lease, tenantID, userID)
	assert.Equal(t, 1, p.invNoStableRef, "invoice-mode settle with no transaction_reference is counted")
	require.Equal(t, 1, corr.calls, "still settles — the import must not drop the payment")
	assert.Empty(t, corr.last.ReceiptRef, "allocation is un-keyed")

	// With a transaction_reference → no count, and the ref flows through as the
	// idempotency key.
	corr2 := &fakeCorrelator{}
	p2 := &RenterPaymentImportProcessor{
		invoiceBridge: NewInvoicePaymentBridge(&fakeInvoiceWriter{result: createdResult("INV-2")}, corr2),
		renterRepo:    &mockRenterRepo{renter: renter},
	}
	rec := baseRec()
	rec["transaction_reference"] = "TX-STABLE-1"
	p2.maybeSettleInlineInvoice(ctx, rec, payment, lease, tenantID, userID)
	assert.Equal(t, 0, p2.invNoStableRef, "a stable reference is re-import-safe")
	require.Equal(t, 1, corr2.calls)
	assert.Equal(t, "TX-STABLE-1", corr2.last.ReceiptRef, "the reference is the idempotency key")
}

// The hook gates on the invoice_* block and a wired bridge.
func TestMaybeSettleInlineInvoice_NoOps(t *testing.T) {
	ctx := context.Background()
	payment := &rentalDomain.RentPayment{}
	lease := &rentalDomain.Lease{}

	// nil bridge → no-op, no panic.
	(&RenterPaymentImportProcessor{}).maybeSettleInlineInvoice(
		ctx, map[string]string{"legacy_invoice_id": "FAC-1"}, payment, lease, domain.NewID(), domain.NewID())

	// bridge wired but no legacy_invoice_id → bridge untouched.
	writer := &fakeInvoiceWriter{}
	p := &RenterPaymentImportProcessor{invoiceBridge: NewInvoicePaymentBridge(writer, &fakeCorrelator{})}
	p.maybeSettleInlineInvoice(ctx, map[string]string{"amount_paid": "200000"}, payment, lease, domain.NewID(), domain.NewID())
	assert.Equal(t, 0, writer.calls, "no invoice block → no upsert")
}
