package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func ownerPayment(amount int64) RecordOwnerPaymentRequest {
	return RecordOwnerPaymentRequest{Date: time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC), Amount: amount}
}

func TestRecordOwnerPayment_DefaultsToThisFilesInstalmentsByDueDate(t *testing.T) {
	h := newStmtHarness(t)
	past := h.mem.addDossier(h.owner, h.profile, h.asset, 2024, "20240000000001", 400_000)
	current := h.mem.addDossier(h.owner, h.profile, h.asset, 2026, "20260000000001", 400_000)
	h.mem.payThroughCenter(past, 1, 100_000)

	res, err := h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, current, ownerPayment(250_000), h.user)
	require.NoError(t, err)

	assert.Equal(t, []int64{100_000, 100_000, 50_000, 0}, h.paidByInstalment(current), "this tax file's instalments, by due date")
	assert.Equal(t, []int64{100_000, 0, 0, 0}, h.paidByInstalment(past), "another year is paid only when the agency chooses it")
	require.Len(t, res.Applied, 3)
	assert.Equal(t, 2026, res.Applied[0].FiscalYear)
	assert.Equal(t, domain.ReceiptMissing, res.ReceiptStatus, "counts at once, receipt missing until it is in")
	require.NotNil(t, res.PaymentID)
	for _, p := range h.mem.payments {
		assert.Equal(t, domain.PaymentSourceOwnerDirect, p.Source)
		assert.Equal(t, "owner", p.PaidBy)
		assert.Equal(t, *res.PaymentID, *p.GroupID)
	}
	// One payment event per tax file touched; the reserve and the ledger are not involved.
	assert.Equal(t, []string{"tax.payment.recorded"}, h.events.types())
	assert.Equal(t, domain.PaymentSourceOwnerDirect, h.events.events[0].GetPayload().(map[string]any)["source"])

	// The agency chooses a past year's instalment from the current file: allowed for the same taxpayer.
	pastDetail, _ := h.mem.GetDossier(context.Background(), h.mem.tenant, past)
	req := ownerPayment(60_000)
	req.Allocations = []OwnerPaymentAllocationInput{{InstallmentID: pastDetail.Obligations[1].ID, Amount: 60_000}}
	_, err = h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, current, req, h.user)
	require.NoError(t, err)
	assert.Equal(t, []int64{100_000, 60_000, 0, 0}, h.paidByInstalment(past))
}

func TestRecordOwnerPayment_ExplicitAllocationsAndTheirChecks(t *testing.T) {
	h := newStmtHarness(t)
	d := h.mem.addDossier(h.owner, h.profile, h.asset, 2026, "20260000000001", 400_000)
	detail, _ := h.mem.GetDossier(context.Background(), h.mem.tenant, d)
	third, fourth := detail.Obligations[2].ID, detail.Obligations[3].ID

	req := ownerPayment(130_000)
	req.ReceiptNumber = "R-2026-77"
	req.AccountingPost = "908"
	req.Allocations = []OwnerPaymentAllocationInput{{InstallmentID: fourth, Amount: 30_000}, {InstallmentID: third, Amount: 100_000}}
	res, err := h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, d, req, h.user)
	require.NoError(t, err)
	assert.Equal(t, domain.ReceiptReceived, res.ReceiptStatus, "a receipt number is in")
	assert.Equal(t, []int64{0, 0, 100_000, 30_000}, h.paidByInstalment(d))

	// More than an instalment still owes, allocations that do not add up, an instalment of nobody's file.
	over := ownerPayment(80_000)
	over.Allocations = []OwnerPaymentAllocationInput{{InstallmentID: fourth, Amount: 80_000}}
	_, err = h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, d, over, h.user)
	assert.Equal(t, domain.ErrCodePaymentOverallocated, fiscalCode(t, err))
	short := ownerPayment(80_000)
	short.Allocations = []OwnerPaymentAllocationInput{{InstallmentID: fourth, Amount: 10_000}}
	_, err = h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, d, short, h.user)
	assert.Equal(t, domain.ErrCodePaymentInvalidAllocation, fiscalCode(t, err))
	ghost := ownerPayment(10_000)
	ghost.Allocations = []OwnerPaymentAllocationInput{{InstallmentID: sharedDomain.NewID(), Amount: 10_000}}
	_, err = h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, d, ghost, h.user)
	assert.Equal(t, domain.ErrCodePaymentObligationNotFound, fiscalCode(t, err))
	// More than the file owes in all.
	_, err = h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, d, ownerPayment(5_000_000), h.user)
	assert.Equal(t, domain.ErrCodePaymentOverallocated, fiscalCode(t, err))
	assert.Equal(t, []int64{0, 0, 100_000, 30_000}, h.paidByInstalment(d), "a refused payment writes nothing")
}

func TestCancelPayment_WhileNoReceiptIsVerified(t *testing.T) {
	h := newStmtHarness(t)
	d := h.mem.addDossier(h.owner, h.profile, h.asset, 2026, "20260000000001", 400_000)
	res, err := h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, d, ownerPayment(150_000), h.user)
	require.NoError(t, err)
	require.Equal(t, []int64{100_000, 50_000, 0, 0}, h.paidByInstalment(d))

	require.NoError(t, h.payment.CancelPayment(context.Background(), h.mem.tenant, d, *res.PaymentID, h.user))
	assert.Equal(t, []int64{0, 0, 0, 0}, h.paidByInstalment(d), "a cancelled payment stops counting as paid")
	require.NoError(t, h.payment.CancelPayment(context.Background(), h.mem.tenant, d, *res.PaymentID, h.user), "cancelling again changes nothing")

	// A payment whose receipt is verified, and a payment that is not the owner's, stay.
	res, err = h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, d, ownerPayment(50_000), h.user)
	require.NoError(t, err)
	for _, p := range h.mem.payments {
		if p.GroupID != nil && *p.GroupID == *res.PaymentID {
			p.ReceiptStatus = domain.ReceiptVerified
		}
	}
	assert.Equal(t, domain.ErrCodePaymentNotCancellable, fiscalCode(t, h.payment.CancelPayment(context.Background(), h.mem.tenant, d, *res.PaymentID, h.user)))
	assert.Equal(t, domain.ErrCodePaymentNotFound, fiscalCode(t, h.payment.CancelPayment(context.Background(), h.mem.tenant, d, sharedDomain.NewID(), h.user)))
	assert.Equal(t, []int64{50_000, 0, 0, 0}, h.paidByInstalment(d))
}

func TestRecordPaidToDate_WritesOnlyWhatIsAboveWhatMaagiHolds(t *testing.T) {
	h := newStmtHarness(t)
	d := h.mem.addDossier(h.owner, h.profile, h.asset, 2026, "20260000000001", 400_000)
	h.mem.payThroughCenter(d, 1, 60_000) // an expense copied as a payment in P0.4a, say
	paidTo := func(amount int64) (*RecordedPaymentResponse, error) {
		return h.payment.RecordPaidToDate(context.Background(), h.mem.tenant, d, RecordPaidToDateRequest{Date: time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC), Amount: amount}, h.user)
	}

	res, err := paidTo(250_000)
	require.NoError(t, err)
	assert.Equal(t, int64(190_000), res.Amount, "250 000 to date, 60 000 already held")
	assert.Equal(t, int64(60_000), res.Held)
	assert.Equal(t, []int64{100_000, 100_000, 50_000, 0}, h.paidByInstalment(d), "applied by due date")
	for _, p := range h.mem.payments {
		assert.Equal(t, domain.PaymentSourceMigration, p.Source)
		assert.Empty(t, p.ReceiptStatus, "to confirm with a statement, no receipt")
	}

	// The same amount again writes nothing.
	res, err = paidTo(250_000)
	require.NoError(t, err)
	assert.Nil(t, res.PaymentID)
	assert.Len(t, h.mem.payments, 3)

	// Below what MAAGI holds: refused with the amount it holds.
	_, err = paidTo(200_000)
	var fe *domain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, domain.ErrCodePaymentPaidToDateBelowHeld, fe.Code)
	assert.Equal(t, int64(250_000), fe.Data["held"])

	// More than the file owes.
	_, err = paidTo(900_000)
	assert.Equal(t, domain.ErrCodePaymentOverallocated, fiscalCode(t, err))
}

func TestOwnerPayment_TakesOverTheOpeningPaymentOfAStatement(t *testing.T) {
	h := newStmtHarness(t)
	d := h.mem.addDossier(h.owner, h.profile, h.asset, 2026, "20260000000001", 400_000)
	// The DGI shows 150 000 paid that MAAGI did not know of.
	h.record(h.create(stmtRow(2026, "20260000000001", 400_000, 150_000, 250_000)).ID)
	require.Equal(t, []int64{100_000, 50_000, 0, 0}, h.paidByInstalment(d))

	// The agency now enters the owner's payment of 100 000 with its receipt: it replaces that much of the opening payment.
	res, err := h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, d, ownerPayment(100_000), h.user)
	require.NoError(t, err)
	assert.Equal(t, int64(100_000), res.ReplacedOpening)
	assert.Equal(t, int64(150_000), sumPaid(h.paidByInstalment(d)), "what the DGI shows is not counted twice")
	var openings int64
	for _, p := range h.mem.payments {
		if p.Source == domain.PaymentSourceDgiStatement && p.Status == string(domain.PaymentStatusCompleted) {
			openings += p.Amount
		}
	}
	assert.Equal(t, int64(50_000), openings)

	// A second payment replaces what is left of it, never more.
	res, err = h.payment.RecordOwnerPayment(context.Background(), h.mem.tenant, d, ownerPayment(80_000), h.user)
	require.NoError(t, err)
	assert.Equal(t, int64(50_000), res.ReplacedOpening)
	assert.Equal(t, int64(180_000), sumPaid(h.paidByInstalment(d)))

	// A later statement on top: the DGI still shows 150 000, MAAGI holds 180 000 now.
	later := h.record(h.create(stmtRow(2026, "20260000000001", 400_000, 150_000, 250_000)).ID)
	assert.Contains(t, codes(later.Rows[0]), domain.DiffPaidInMaagiNotBooked)
}

func TestVerifiedWithholdingCreditTakesOverTheOpeningPayment(t *testing.T) {
	h := newStmtHarness(t)
	d := h.mem.addDossier(h.owner, h.profile, h.asset, 2026, "20260000000001", 400_000)
	h.record(h.create(stmtRow(2026, "20260000000001", 400_000, 120_000, 280_000)).ID)
	property := h.mem.assetProps[h.asset][0].ID

	require.NoError(t, h.payment.ReplaceForCredit(context.Background(), h.mem.tenant, h.owner, property, 2026, "withholding:proof-1:2026", 70_000))
	// The credit itself is stored by the proof service; here only the opening payment gives way.
	assert.Equal(t, int64(50_000), sumPaid(h.paidByInstalment(d)))
	// A replay of the same credit replaces nothing twice.
	require.NoError(t, h.payment.ReplaceForCredit(context.Background(), h.mem.tenant, h.owner, property, 2026, "withholding:proof-1:2026", 70_000))
	assert.Equal(t, int64(50_000), sumPaid(h.paidByInstalment(d)))
}

func sumPaid(v []int64) int64 {
	var t int64
	for _, x := range v {
		t += x
	}
	return t
}
