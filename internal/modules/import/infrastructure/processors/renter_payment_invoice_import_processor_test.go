package processors

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// fakeRecorder records how the invoice-native importer settled each payment.
type fakeRecorder struct {
	settled    []financialServices.RecordInvoicePaymentInput
	unlinked   []financialServices.RecordInvoicePaymentInput
	unlinkedRs []string
	err        error // returned by both record calls (nothing is recorded then)
}

func (f *fakeRecorder) RecordInvoicePayment(_ context.Context, in financialServices.RecordInvoicePaymentInput) (financialServices.RecordInvoicePaymentResult, error) {
	if f.err != nil {
		return financialServices.RecordInvoicePaymentResult{}, f.err
	}
	f.settled = append(f.settled, in)
	return financialServices.RecordInvoicePaymentResult{PaymentID: domain.NewID()}, nil
}
func (f *fakeRecorder) RecordUnlinkedPayment(_ context.Context, in financialServices.RecordInvoicePaymentInput, reason string) (domain.ID, error) {
	if f.err != nil {
		return domain.ID{}, f.err
	}
	f.unlinked = append(f.unlinked, in)
	f.unlinkedRs = append(f.unlinkedRs, reason)
	return domain.NewID(), nil
}

func newRPInvoiceProc(rec *fakeRecorder, writer *fakeInvoiceWriter) *RenterPaymentInvoiceImportProcessor {
	return NewRenterPaymentInvoiceImportProcessor(writer, fakeClientResolver{client: resolvedClient()}, rec)
}

func paymentRow() map[string]string {
	return map[string]string{
		"renter_code": "RNT-1", "amount_paid": "200000", "currency": "XOF",
		"payment_method": "cash", "paid_date": "2025-03-04", "transaction_reference": "TX-1",
		"legacy_invoice_id": "FAC-2025-0001", "invoice_issue_date": "2025-02-15",
		"invoice_total": "200000",
	}
}

// A row with an invoice block → upserts the invoice + settles by reference
// (financial.payments identity), never unlinked.
func TestRPInvoice_SettlesViaInvoice(t *testing.T) {
	rec := &fakeRecorder{}
	writer := &fakeInvoiceWriter{result: createdResult("INV-1")}
	proc := newRPInvoiceProc(rec, writer)

	res, err := proc.ProcessRecord(context.Background(), paymentRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	require.True(t, res.Success)
	assert.Equal(t, 1, writer.calls, "invoice upserted")
	require.Len(t, rec.settled, 1, "payment settled by reference")
	assert.Empty(t, rec.unlinked, "not unlinked")
	require.NotNil(t, rec.settled[0].InvoiceID, "settled against the upserted invoice")
	assert.Equal(t, "TX-1", rec.settled[0].ReceiptRef, "receipt = idempotency key")
	assert.Equal(t, 1, proc.settled)
}

// A row with no invoice reference → recorded flagged for reconciliation, money kept.
func TestRPInvoice_NoInvoice_RecordsUnlinked(t *testing.T) {
	rec := &fakeRecorder{}
	writer := &fakeInvoiceWriter{}
	proc := newRPInvoiceProc(rec, writer)

	row := paymentRow()
	delete(row, "legacy_invoice_id")
	res, err := proc.ProcessRecord(context.Background(), row, domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	require.True(t, res.Success, "record+flag must not fail the row")
	assert.Equal(t, 0, writer.calls, "no invoice to upsert")
	assert.Empty(t, rec.settled)
	require.Len(t, rec.unlinked, 1, "recorded as unattributed")
	assert.Contains(t, rec.unlinkedRs[0], "no invoice reference")
	assert.Equal(t, 1, proc.unlinked)
}

// A collision-skipped invoice (writer returns nil invoice) → payment recorded flagged.
func TestRPInvoice_CollisionSkip_RecordsUnlinked(t *testing.T) {
	rec := &fakeRecorder{}
	writer := &fakeInvoiceWriter{result: financialServices.UpsertResult{}} // nil invoice
	proc := newRPInvoiceProc(rec, writer)

	res, err := proc.ProcessRecord(context.Background(), paymentRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	require.True(t, res.Success)
	assert.Equal(t, 1, writer.calls)
	assert.Empty(t, rec.settled)
	require.Len(t, rec.unlinked, 1)
	assert.Contains(t, rec.unlinkedRs[0], "collision")
}

// No transaction_reference → still settles but is counted not-re-import-safe.
func TestRPInvoice_NoStableRef_Counted(t *testing.T) {
	rec := &fakeRecorder{}
	writer := &fakeInvoiceWriter{result: createdResult("INV-1")}
	proc := newRPInvoiceProc(rec, writer)

	row := paymentRow()
	delete(row, "transaction_reference")
	_, err := proc.ProcessRecord(context.Background(), row, domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	assert.Equal(t, 1, proc.noStableRef, "missing transaction_reference is counted")
	require.Len(t, rec.settled, 1)
	assert.Empty(t, rec.settled[0].ReceiptRef)
}

func TestRPInvoice_Validation(t *testing.T) {
	proc := newRPInvoiceProc(&fakeRecorder{}, &fakeInvoiceWriter{})
	// Missing both lease_id and renter_code, and amount.
	res, err := proc.ProcessRecord(context.Background(), map[string]string{}, domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	assert.False(t, res.Success)
	require.NotEmpty(t, res.ValidationErrors)
}

func TestRPInvoice_EntityType(t *testing.T) {
	proc := newRPInvoiceProc(&fakeRecorder{}, &fakeInvoiceWriter{})
	assert.Equal(t, importDomain.EntityTypeRenterPaymentsInvoice, proc.GetEntityType())
}

// An invoice created inline (not already present) gets its renter-AR charge posted
// via the wired charge poster — so a settled inline invoice isn't chargeless.
func TestRPInvoice_InlineCreate_PostsCharge(t *testing.T) {
	rec := &fakeRecorder{}
	writer := &fakeInvoiceWriter{result: createdResult("INV-1")}
	cp := &fakeChargePoster{}
	proc := newRPInvoiceProc(rec, writer).WithChargePoster(cp)

	res, err := proc.ProcessRecord(context.Background(), paymentRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	require.True(t, res.Success)
	assert.Equal(t, 1, cp.calls, "charge posted for the inline-created invoice")
	require.Len(t, rec.settled, 1, "and the payment still settles it")
}

// An already-present invoice (created by the dedicated invoice import) does NOT get
// a re-posted charge from the payment importer.
func TestRPInvoice_AlreadyPresent_NoChargeRepost(t *testing.T) {
	rec := &fakeRecorder{}
	r := createdResult("INV-1")
	r.AlreadyPresent = true
	writer := &fakeInvoiceWriter{result: r}
	cp := &fakeChargePoster{}
	proc := newRPInvoiceProc(rec, writer).WithChargePoster(cp)

	res, err := proc.ProcessRecord(context.Background(), paymentRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	require.True(t, res.Success)
	assert.Equal(t, 0, cp.calls, "no charge re-post for an already-present invoice")
	require.Len(t, rec.settled, 1, "payment still settles")
}

// A correcting legacy invoice for a lease and period that already has one: no second
// invoice; the payment is kept, flagged for review.
func TestRPInvoice_DuplicateLeasePeriodInvoice_RecordsUnlinked(t *testing.T) {
	rec := &fakeRecorder{}
	writer := &fakeInvoiceWriter{err: errors.New(`create invoice (pgx): ERROR: duplicate key value violates unique constraint "uq_invoice_lease_role_period" (SQLSTATE 23505)`)}
	proc := newRPInvoiceProc(rec, writer)

	res, err := proc.ProcessRecord(context.Background(), paymentRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
	require.NoError(t, err)
	require.True(t, res.Success, "the money is kept, not failed")
	assert.Empty(t, rec.settled)
	require.Len(t, rec.unlinked, 1)
	assert.Contains(t, rec.unlinkedRs[0], "duplicates the invoice already imported for this lease and period")
}

// A receipt already recorded (listed twice in the legacy file, or a re-import) is an
// idempotent skip, whether the payment settles an invoice or is recorded flagged.
func TestRPInvoice_DuplicateReceipt_Skipped(t *testing.T) {
	dup := errors.New(`persist payment: ERROR: duplicate key value violates unique constraint "uq_payments_manual_receipt" (SQLSTATE 23505)`)
	cases := map[string]*fakeInvoiceWriter{
		"settling an invoice": {result: createdResult("INV-1")},
		"recorded flagged":    {result: financialServices.UpsertResult{}}, // collision skip → unlinked
	}
	for name, writer := range cases {
		t.Run(name, func(t *testing.T) {
			proc := newRPInvoiceProc(&fakeRecorder{err: dup}, writer)
			res, err := proc.ProcessRecord(context.Background(), paymentRow(), domain.NewID(), domain.NewID(), importDomain.ProcessOptions{})
			require.NoError(t, err)
			require.True(t, res.Success)
			assert.Equal(t, importDomain.ImportActionSkipped, res.Action)
			assert.Equal(t, "payment receipt TX-1 already imported", res.Metadata["skip_reason"])
		})
	}
}
