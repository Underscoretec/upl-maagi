package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

func receiptInput(lines ...ReceiptLineInput) ReceiptInput {
	date := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	return ReceiptInput{TenantID: sharedDomain.NewID(), Number: " Q-1 ", Date: &date, AccountingPost: " 908 ", Amount: 300_000, Currency: "xof",
		Lines: lines, CreatedBy: sharedDomain.NewID()}
}

func allocLine(amount int64) ReceiptLineInput {
	id := sharedDomain.NewID()
	return ReceiptLineInput{AllocationID: &id, Amount: amount}
}

func codeOf(t *testing.T, err error) string {
	t.Helper()
	fe, ok := err.(*FiscalError)
	require.True(t, ok, "got %v", err)
	return fe.Code
}

func TestNewReceipt_LinesAddUpAndTheGapIsAllowed(t *testing.T) {
	r, err := NewReceipt(receiptInput(allocLine(100_000), allocLine(150_000)))
	require.NoError(t, err)
	assert.Equal(t, ReceiptStatusReceived, r.Status)
	assert.Equal(t, "Q-1", r.Number)
	assert.Equal(t, "908", r.AccountingPost)
	assert.Equal(t, "XOF", r.Currency)
	assert.Equal(t, time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC), *r.Date, "a calendar date")
	assert.Equal(t, int64(250_000), r.LinesTotal())
	assert.Equal(t, int64(50_000), r.Gap())
	assert.Equal(t, []int{1, 2}, []int{r.Lines[0].Position, r.Lines[1].Position})

	over, err := NewReceipt(receiptInput(allocLine(400_000)))
	require.NoError(t, err)
	assert.Equal(t, int64(-100_000), over.Gap(), "lines above the receipt are shown too")
}

func TestNewReceipt_Validation(t *testing.T) {
	id := sharedDomain.NewID()
	_, err := NewReceipt(receiptInput(ReceiptLineInput{AllocationID: &id, PaymentID: &id, Amount: 1}))
	assert.Equal(t, ErrCodeReceiptInvalidLine, codeOf(t, err), "one payment per line")
	_, err = NewReceipt(receiptInput(ReceiptLineInput{Amount: 1}))
	assert.Equal(t, ErrCodeReceiptInvalidLine, codeOf(t, err))
	_, err = NewReceipt(receiptInput(allocLine(0)))
	assert.Equal(t, ErrCodeReceiptInvalidLine, codeOf(t, err))
	_, err = NewReceipt(receiptInput(ReceiptLineInput{AllocationID: &id, Amount: 1}, ReceiptLineInput{AllocationID: &id, Amount: 2}))
	assert.Equal(t, ErrCodeReceiptPaymentAlreadyProven, codeOf(t, err))

	in := receiptInput(allocLine(1))
	in.Number = " "
	_, err = NewReceipt(in)
	assert.Equal(t, ErrCodeReceiptNumberRequired, codeOf(t, err))
	in = receiptInput(allocLine(1))
	in.Date = nil
	_, err = NewReceipt(in)
	assert.Equal(t, ErrCodeReceiptDateRequired, codeOf(t, err))
	in = receiptInput(allocLine(1))
	in.Amount = 0
	_, err = NewReceipt(in)
	assert.Equal(t, ErrCodeInvalidAmount, codeOf(t, err))
	in = receiptInput(allocLine(1))
	in.Currency = ""
	_, err = NewReceipt(in)
	assert.Equal(t, ErrCodeFeeCurrencyMismatch, codeOf(t, err))
	_, err = NewReceipt(receiptInput())
	assert.Equal(t, ErrCodeReceiptPaymentsRequired, codeOf(t, err), "no payment and no file")
}

func TestNewReceipt_FromItsFileAloneIsToComplete(t *testing.T) {
	file := sharedDomain.NewID()
	in := receiptInput()
	in.FileID, in.Number, in.Date, in.Amount = &file, "", nil, 0
	r, err := NewReceipt(in)
	require.NoError(t, err)
	assert.Equal(t, ReceiptStatusToComplete, r.Status)
	assert.False(t, r.FileMissing())
	assert.Nil(t, r.Date)
}

func TestReceipt_VerifyAndUnverify(t *testing.T) {
	r, err := NewReceipt(receiptInput(allocLine(100_000)))
	require.NoError(t, err)
	by, at := sharedDomain.NewID(), time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)

	assert.Equal(t, ErrCodeReceiptFileRequired, codeOf(t, r.Verify(by, ReceiptVerifiedByAgent, at)), "no file, no verification")
	require.NoError(t, r.AttachFile(sharedDomain.NewID(), at))
	require.NoError(t, r.Verify(by, ReceiptVerifiedByAgent, at))
	assert.Equal(t, ReceiptStatusVerified, r.Status)
	assert.Equal(t, ReceiptVerifiedByAgent, r.VerifiedSource)
	assert.Equal(t, by, *r.VerifiedBy)
	assert.Equal(t, ErrCodeReceiptVerified, codeOf(t, r.Verify(by, ReceiptVerifiedByAgent, at)))
	assert.Equal(t, ErrCodeReceiptVerified, codeOf(t, r.AttachFile(sharedDomain.NewID(), at)))
	assert.Equal(t, ErrCodeReceiptVerified, codeOf(t, r.SetContent(receiptInput(allocLine(1)))))

	r.Unverify(at)
	assert.Equal(t, ReceiptStatusReceived, r.Status)
	assert.Nil(t, r.VerifiedBy)
	assert.Nil(t, r.VerifiedAt)
	assert.Empty(t, r.VerifiedSource)
	r.Unverify(at) // nothing to reopen

	// The DGI verifies a receipt it read itself.
	require.NoError(t, r.Verify(sharedDomain.ID{}, ReceiptVerifiedByDGI, at))
	assert.Equal(t, ReceiptVerifiedByDGI, r.VerifiedSource)
	assert.Nil(t, r.VerifiedBy)
}

func TestReceipt_VerifyNeedsPayments(t *testing.T) {
	file := sharedDomain.NewID()
	in := receiptInput()
	in.FileID = &file
	r, err := NewReceipt(in)
	require.NoError(t, err)
	assert.Equal(t, ErrCodeReceiptPaymentsRequired, codeOf(t, r.Verify(sharedDomain.NewID(), ReceiptVerifiedByAgent, time.Now())))
}

func TestReceiptEvents_CarryThePaymentsTaxFilesAndOwners(t *testing.T) {
	r, err := NewReceipt(receiptInput(allocLine(100_000)))
	require.NoError(t, err)
	dossier, owner, other := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	alloc, payment := sharedDomain.NewID(), sharedDomain.NewID()
	scopes := []ReceiptLineScope{
		{AllocationID: &alloc, ArticleNumber: "20260000000001", Amount: 100_000, DossierID: dossier, OwnerID: owner},
		{PaymentID: &payment, Amount: 50_000, DossierID: dossier, OwnerID: other},
	}
	e := NewReceiptVerifiedEvent(r, scopes, sharedDomain.NewID())
	assert.Equal(t, EventTypeReceiptVerified, e.GetEventType())
	p := e.GetPayload().(map[string]any)
	assert.Equal(t, r.TenantID.String(), p["tenant_id"])
	assert.Equal(t, r.ID.String(), p["receipt_id"])
	assert.Equal(t, "Q-1", p["number"])
	assert.Equal(t, "908", p["accounting_post"])
	assert.Equal(t, []string{dossier.String()}, p["dossier_ids"])
	assert.Equal(t, []string{owner.String(), other.String()}, p["owner_ids"])
	lines := p["lines"].([]map[string]any)
	require.Len(t, lines, 2)
	assert.Equal(t, alloc.String(), lines[0]["allocation_id"])
	assert.Equal(t, payment.String(), lines[1]["payment_id"])
	assert.Equal(t, EventTypeReceiptRecorded, NewReceiptRecordedEvent(r, scopes, sharedDomain.NewID()).GetEventType())
}
