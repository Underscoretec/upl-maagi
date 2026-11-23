package domain

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

// ============================================================================
// Wave 1 — ClearanceStatus domain methods
// ============================================================================

// newPaymentWithClearance returns a minimal RentPayment with the given
// clearance_status; used by clearance tests to avoid repeating boilerplate.
func newPaymentWithClearance(status ClearanceStatus) *RentPayment {
	userID := sharedDomain.NewID()
	return &RentPayment{
		AmountDue:       sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		AmountPaid:      sharedDomain.Money{Amount: 0, Currency: "XOF"},
		Status:          PaymentStatusPending,
		ClearanceStatus: status,
		CreatedBy:       userID,
		UpdatedBy:       userID,
	}
}

// TestClearanceStatus_DefaultIsCleared verifies that NewRentPayment produces a
// payment with clearance_status='cleared'. The application service is
// responsible for calling MarkPendingClearance() for async payment methods.
func TestClearanceStatus_DefaultIsCleared(t *testing.T) {
	leaseID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	amountDue := sharedDomain.Money{Amount: 100000, Currency: "XOF"}

	p, err := NewRentPayment(leaseID, amountDue, time.Now().Add(24*time.Hour), tenantID, userID)
	require.NoError(t, err)

	assert.Equal(t, ClearanceStatusCleared, p.ClearanceStatus,
		"new payments must default to cleared; service flips to pending for async methods")
}

// TestMarkPendingClearance_RequiresInitialCleared verifies that
// MarkPendingClearance only succeeds when the current clearance_status is
// 'cleared' (the initial default). It must reject payments already in
// 'pending' or 'reversed' state.
func TestMarkPendingClearance_RequiresInitialCleared(t *testing.T) {
	t.Run("from_cleared_succeeds", func(t *testing.T) {
		p := newPaymentWithClearance(ClearanceStatusCleared)
		require.NoError(t, p.MarkPendingClearance())
		assert.Equal(t, ClearanceStatusPending, p.ClearanceStatus)
	})

	t.Run("from_pending_rejected", func(t *testing.T) {
		p := newPaymentWithClearance(ClearanceStatusPending)
		err := p.MarkPendingClearance()
		assert.Error(t, err)
		assert.Equal(t, ClearanceStatusPending, p.ClearanceStatus, "status must not change on error")
	})

	t.Run("from_reversed_rejected", func(t *testing.T) {
		p := newPaymentWithClearance(ClearanceStatusReversed)
		err := p.MarkPendingClearance()
		assert.Error(t, err)
		assert.Equal(t, ClearanceStatusReversed, p.ClearanceStatus, "status must not change on error")
	})
}

// TestClear_FromPending_OK_SetsTimestampAndReference verifies that Clear()
// transitions a pending payment to cleared and records the timestamp,
// clearance reference, and clearing actor.
func TestClear_FromPending_OK_SetsTimestampAndReference(t *testing.T) {
	p := newPaymentWithClearance(ClearanceStatusPending)
	clearedBy := sharedDomain.NewID()
	at := time.Now()

	err := p.Clear(at, "BANK-REF-001", clearedBy)
	require.NoError(t, err)

	assert.Equal(t, ClearanceStatusCleared, p.ClearanceStatus)
	require.NotNil(t, p.ClearedAt)
	assert.Equal(t, at, *p.ClearedAt)
	assert.Equal(t, "BANK-REF-001", p.ClearanceReference)
	require.NotNil(t, p.ClearedBy)
	assert.Equal(t, clearedBy, *p.ClearedBy)
}

// TestClear_FromCleared_Rejected verifies the idempotency boundary: clearing
// an already-cleared payment must return an error (409 in the service layer).
func TestClear_FromCleared_Rejected(t *testing.T) {
	p := newPaymentWithClearance(ClearanceStatusCleared)
	err := p.Clear(time.Now(), "BANK-REF-002", sharedDomain.NewID())

	assert.Error(t, err)
	assert.Equal(t, ClearanceStatusCleared, p.ClearanceStatus, "status must not change on error")
}

// TestReverse_FromCleared_ReturnsPriorCleared verifies that reversing a
// cleared payment transitions to reversed and returns 'cleared' as the prior
// state, enabling the caller to unwind the ledger and invoice.
func TestReverse_FromCleared_ReturnsPriorCleared(t *testing.T) {
	p := newPaymentWithClearance(ClearanceStatusCleared)
	reversedBy := sharedDomain.NewID()
	at := time.Now()

	prior, err := p.Reverse(at, "NSF — cheque returned", reversedBy)
	require.NoError(t, err)

	assert.Equal(t, ClearanceStatusCleared, prior)
	assert.Equal(t, ClearanceStatusReversed, p.ClearanceStatus)
	require.NotNil(t, p.ReversedAt)
	assert.Equal(t, at, *p.ReversedAt)
	assert.Equal(t, "NSF — cheque returned", p.ReversalReason)
	require.NotNil(t, p.ReversedBy)
	assert.Equal(t, reversedBy, *p.ReversedBy)
}

// TestReverse_FromPending_ReturnsPriorPending_NoLedgerImpact verifies that
// reversing a pending (never-cleared) payment transitions to reversed and
// returns 'pending' as the prior state. The caller must NOT attempt to unwind
// the ledger or invoice when prior is 'pending' (nothing was posted yet).
func TestReverse_FromPending_ReturnsPriorPending_NoLedgerImpact(t *testing.T) {
	p := newPaymentWithClearance(ClearanceStatusPending)

	prior, err := p.Reverse(time.Now(), "Operator cancelled — wrong amount", sharedDomain.NewID())
	require.NoError(t, err)

	assert.Equal(t, ClearanceStatusPending, prior,
		"prior state must be pending so the caller knows no ledger unwind is needed")
	assert.Equal(t, ClearanceStatusReversed, p.ClearanceStatus)
}

// TestReverse_AlreadyReversed_ReturnsError verifies the guard against
// double-reversals. The second call must return an error and leave the state
// unchanged.
func TestReverse_AlreadyReversed_ReturnsError(t *testing.T) {
	p := newPaymentWithClearance(ClearanceStatusReversed)

	_, err := p.Reverse(time.Now(), "double reverse attempt", sharedDomain.NewID())
	assert.Error(t, err)
	assert.Equal(t, ClearanceStatusReversed, p.ClearanceStatus)
}

// TestSetUnappliedAmount_ValidatesNonNegative verifies that
// SetUnappliedAmount stores a valid amount and rejects negative values.
func TestSetUnappliedAmount_ValidatesNonNegative(t *testing.T) {
	p := newPaymentWithClearance(ClearanceStatusCleared)

	t.Run("zero_accepted", func(t *testing.T) {
		require.NoError(t, p.SetUnappliedAmount(0))
		assert.Equal(t, int64(0), p.UnappliedAmount)
	})

	t.Run("positive_accepted", func(t *testing.T) {
		require.NoError(t, p.SetUnappliedAmount(20000))
		assert.Equal(t, int64(20000), p.UnappliedAmount)
	})

	t.Run("negative_rejected", func(t *testing.T) {
		err := p.SetUnappliedAmount(-1)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "non-negative")
		// value must be unchanged after an error
		assert.Equal(t, int64(20000), p.UnappliedAmount)
	})
}

func newPaidPayment(amountDue, amountPaid int64) *RentPayment {
	leaseID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	now := time.Now()
	return &RentPayment{
		LeaseID:    leaseID,
		AmountDue:  sharedDomain.Money{Amount: amountDue, Currency: "XOF"},
		AmountPaid: sharedDomain.Money{Amount: amountPaid, Currency: "XOF"},
		DueDate:    now.Add(-24 * time.Hour),
		PaidDate:   &now,
		Status:     PaymentStatusPaid,
		CreatedBy:  userID,
		UpdatedBy:  userID,
	}
}

// ============================================================================
// Bug #379: Refund zeroes out amount_paid — original paid amount is lost
// ============================================================================

func TestRefund_FullRefund_PreservesOriginalPaidAmount(t *testing.T) {
	// Setup: payment of 150,000 XOF fully paid
	payment := newPaidPayment(150000, 150000)
	refundedBy := sharedDomain.NewID()

	// Act: full refund
	err := payment.Refund(
		sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		"Customer requested full refund",
		refundedBy,
	)
	require.NoError(t, err)

	// Assert: status should be refunded
	assert.Equal(t, PaymentStatusRefunded, payment.Status)

	// BUG #379: amount_paid should NOT be zeroed out.
	// The original paid amount must be preserved so the UI can show refund history.
	assert.Equal(t, int64(150000), payment.AmountPaid.Amount,
		"amount_paid should preserve the original paid amount after refund")

	// Refund details should be tracked separately
	assert.Equal(t, int64(150000), payment.RefundAmount.Amount,
		"refund_amount should record how much was refunded")
	assert.Equal(t, "XOF", payment.RefundAmount.Currency)
	assert.NotNil(t, payment.RefundedAt, "refunded_at timestamp should be set")
	assert.Equal(t, "Customer requested full refund", payment.RefundReason)
}

func TestRefund_PartialRefund_PreservesOriginalPaidAmount(t *testing.T) {
	// Setup: payment of 200,000 XOF fully paid
	payment := newPaidPayment(200000, 200000)
	refundedBy := sharedDomain.NewID()

	// Act: partial refund of 50,000
	err := payment.Refund(
		sharedDomain.Money{Amount: 50000, Currency: "XOF"},
		"Overcharge correction",
		refundedBy,
	)
	require.NoError(t, err)

	// Assert: amount_paid stays at original, refund tracked separately
	assert.Equal(t, PaymentStatusRefunded, payment.Status)
	assert.Equal(t, int64(200000), payment.AmountPaid.Amount,
		"amount_paid should stay at original value even for partial refunds")
	assert.Equal(t, int64(50000), payment.RefundAmount.Amount,
		"refund_amount should track the partial refund")
	assert.Equal(t, "Overcharge correction", payment.RefundReason)
}

func TestRefund_CannotExceedPaidAmount(t *testing.T) {
	payment := newPaidPayment(100000, 100000)
	refundedBy := sharedDomain.NewID()

	err := payment.Refund(
		sharedDomain.Money{Amount: 150000, Currency: "XOF"},
		"Trying to refund more than paid",
		refundedBy,
	)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "exceed")
}

func TestRefund_OnlyPaidOrPartialCanBeRefunded(t *testing.T) {
	payment := newPaidPayment(100000, 0)
	payment.Status = PaymentStatusPending
	refundedBy := sharedDomain.NewID()

	err := payment.Refund(
		sharedDomain.Money{Amount: 100000, Currency: "XOF"},
		"Trying to refund pending payment",
		refundedBy,
	)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "paid")
}

func TestRefund_ZeroAmountRejected(t *testing.T) {
	payment := newPaidPayment(100000, 100000)
	refundedBy := sharedDomain.NewID()

	err := payment.Refund(
		sharedDomain.Money{Amount: 0, Currency: "XOF"},
		"Zero refund",
		refundedBy,
	)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "positive")
}

// ============================================================================
// Wave 2 (Option B) — selective per-cheque clearance via ApplyClearance
// ============================================================================

// helper: build a fresh RentPayment (status=pending, amount_paid=0) ready
// for either RecordPendingPayment or RecordPayment. The shared
// newPaidPayment helper hardcodes Status=Paid, which blocks both flows.
func newFreshPayment(due int64) *RentPayment {
	leaseID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	now := time.Now()
	return &RentPayment{
		LeaseID:         leaseID,
		AmountDue:       sharedDomain.Money{Amount: due, Currency: "XOF"},
		AmountPaid:      sharedDomain.Money{Amount: 0, Currency: "XOF"},
		LateFeeAmount:   sharedDomain.Money{Amount: 0, Currency: "XOF"},
		DueDate:         now.Add(-24 * time.Hour),
		Status:          PaymentStatusPending,
		ClearanceStatus: ClearanceStatusCleared, // default for new rows
		CreatedBy:       userID,
		UpdatedBy:       userID,
	}
}

// helper: build a RentPayment with a staged pending intent ready for clearance.
func stagedPendingPayment(due int64, pending int64) *RentPayment {
	p := newFreshPayment(due)
	p.PendingAmount = pending
	p.PendingPaymentMethod = "check"
	p.PendingTransactionID = "CHECK-TEST"
	p.ClearanceStatus = ClearanceStatusPending
	return p
}

func TestApplyClearance_FullClear_FlipsToCleared(t *testing.T) {
	p := stagedPendingPayment(100000, 100000)
	by := sharedDomain.NewID()
	now := time.Now()

	err := p.ApplyClearance(now, "BANK-REF", by, 100000, "check", "CHECK-TEST")
	require.NoError(t, err)

	assert.Equal(t, ClearanceStatusCleared, p.ClearanceStatus, "full clear flips clearance_status")
	assert.Equal(t, int64(100000), p.AmountPaid.Amount, "AmountPaid takes the cleared amount")
	assert.Equal(t, int64(0), p.PendingAmount, "PendingAmount zeroed on full clear")
	assert.Equal(t, "", p.PendingPaymentMethod, "pending method cleared")
	assert.Equal(t, PaymentStatusPaid, p.Status, "Status flips to paid (amount == due)")
	assert.Equal(t, "BANK-REF", p.ClearanceReference)
}

func TestApplyClearance_PartialClear_StaysPending(t *testing.T) {
	p := stagedPendingPayment(100000, 80000)
	by := sharedDomain.NewID()
	now := time.Now()

	// Clear only 30k of the 80k pending.
	err := p.ApplyClearance(now, "PARTIAL-REF", by, 30000, "check", "CHECK-1")
	require.NoError(t, err)

	assert.Equal(t, ClearanceStatusPending, p.ClearanceStatus, "partial clear keeps clearance_status=pending")
	assert.Equal(t, int64(30000), p.AmountPaid.Amount, "applied amount lands in AmountPaid")
	assert.Equal(t, int64(50000), p.PendingAmount, "remaining pending stays")
	assert.Equal(t, "check", p.PendingPaymentMethod, "pending method preserved when partial")
	assert.Equal(t, PaymentStatusPartial, p.Status, "Status reflects partial of due")
	// ClearanceReference is only set on the FINAL clear, not intermediate ones.
	assert.Equal(t, "", p.ClearanceReference, "clearance_reference deferred until final clear")
}

func TestApplyClearance_TwoPartialsSummingToFull_FinalSetsCleared(t *testing.T) {
	p := stagedPendingPayment(100000, 100000)
	by := sharedDomain.NewID()
	now := time.Now()

	require.NoError(t, p.ApplyClearance(now, "", by, 40000, "check", "CHECK-1"))
	assert.Equal(t, ClearanceStatusPending, p.ClearanceStatus)
	assert.Equal(t, int64(60000), p.PendingAmount)

	require.NoError(t, p.ApplyClearance(now, "FINAL-REF", by, 60000, "check", "CHECK-2"))
	assert.Equal(t, ClearanceStatusCleared, p.ClearanceStatus, "second partial brings pending to 0 → cleared")
	assert.Equal(t, int64(100000), p.AmountPaid.Amount)
	assert.Equal(t, int64(0), p.PendingAmount)
	assert.Equal(t, "FINAL-REF", p.ClearanceReference)
}

func TestApplyClearance_AmountExceedsPending_Rejected(t *testing.T) {
	p := stagedPendingPayment(100000, 50000)
	by := sharedDomain.NewID()
	now := time.Now()

	err := p.ApplyClearance(now, "", by, 60000, "check", "CHECK-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "exceeds pending")
}

func TestApplyClearance_NegativeAmount_Rejected(t *testing.T) {
	p := stagedPendingPayment(100000, 50000)
	by := sharedDomain.NewID()
	now := time.Now()

	err := p.ApplyClearance(now, "", by, -10, "check", "CHECK-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "non-negative")
}

func TestApplyClearance_FromNonPending_Rejected(t *testing.T) {
	p := newPaidPayment(100000, 0) // ClearanceStatus=Cleared by default
	by := sharedDomain.NewID()
	now := time.Now()

	err := p.ApplyClearance(now, "", by, 50000, "check", "CHECK-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "clearance_status")
}

// ============================================================================
// RecordPendingPayment — multi-cheque accumulation
// ============================================================================

func TestRecordPendingPayment_AccumulatesAcrossCalls(t *testing.T) {
	p := newFreshPayment(300000)
	by := sharedDomain.NewID()
	xof := func(amt int64) sharedDomain.Money { return sharedDomain.Money{Amount: amt, Currency: "XOF"} }

	require.NoError(t, p.RecordPendingPayment(xof(100000), "bank_transfer", "TRF-1", by))
	assert.Equal(t, int64(100000), p.PendingAmount)
	assert.Equal(t, ClearanceStatusPending, p.ClearanceStatus)
	assert.Equal(t, int64(0), p.AmountPaid.Amount, "AmountPaid untouched by pending intent")

	require.NoError(t, p.RecordPendingPayment(xof(50000), "check", "CHK-1", by))
	assert.Equal(t, int64(150000), p.PendingAmount, "second pending accumulates")
	assert.Equal(t, "check", p.PendingPaymentMethod, "last-write-wins for the method field")
	assert.Equal(t, int64(0), p.AmountPaid.Amount)

	require.NoError(t, p.RecordPendingPayment(xof(80000), "bank_deposit", "DEP-1", by))
	assert.Equal(t, int64(230000), p.PendingAmount)
}

func TestRecordPendingPayment_RejectedAfterReverse(t *testing.T) {
	p := stagedPendingPayment(100000, 50000)
	by := sharedDomain.NewID()
	now := time.Now()

	_, err := p.Reverse(now, "test", by)
	require.NoError(t, err)
	assert.Equal(t, ClearanceStatusReversed, p.ClearanceStatus)

	err = p.RecordPendingPayment(sharedDomain.Money{Amount: 10000, Currency: "XOF"}, "check", "CHK-X", by)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reversed")
}

// ============================================================================
// IF-10 record+flag — MarkUnlinked
// ============================================================================

func TestRentPayment_MarkUnlinked(t *testing.T) {
	rp := &RentPayment{LedgerStatus: "posted"}
	// Pre-existing metadata (cheque details) must survive the flag.
	require.NoError(t, rp.SetChequeDetails("BICICI", "CHQ-1", nil))

	rp.MarkUnlinked("no invoice reference on payment row")

	assert.Equal(t, LedgerStatusUnlinked, rp.LedgerStatus, "flag sets ledger_status=unlinked")

	var m map[string]interface{}
	require.NoError(t, json.Unmarshal(rp.Metadata, &m))
	assert.Equal(t, "no invoice reference on payment row", m["unlinked_reason"], "reason recorded for reconciliation")
	assert.Equal(t, "BICICI", m["cheque_bank"], "MarkUnlinked must not clobber existing metadata")
}
