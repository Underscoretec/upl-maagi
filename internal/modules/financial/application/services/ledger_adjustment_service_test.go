package services_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Domain aggregate unit tests — no DB required
// ---------------------------------------------------------------------------

func TestLedgerAdjustment_NewLedgerAdjustment(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	accountID := sharedDomain.NewID()
	money := sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")

	t.Run("valid creation succeeds", func(t *testing.T) {
		adj, err := domain.NewLedgerAdjustment(
			tenantID, actorID, accountID, "owner", money,
			domain.LedgerEntryTypeCredit,
			"Correction for data entry error 2024", // ≥ 20 chars
			domain.AdjustmentReasonDataEntryError,
		)
		require.NoError(t, err)
		assert.Equal(t, domain.AdjustmentStatusDraft, adj.Status)
		assert.Empty(t, adj.SupportingDocumentIDs)
		assert.NotEmpty(t, adj.ID)
	})

	t.Run("description too short is rejected", func(t *testing.T) {
		_, err := domain.NewLedgerAdjustment(
			tenantID, actorID, accountID, "owner", money,
			domain.LedgerEntryTypeCredit,
			"Too short", // < 20 chars
			domain.AdjustmentReasonDataEntryError,
		)
		require.Error(t, err)
		domErr, ok := err.(*sharedDomain.DomainError)
		require.True(t, ok)
		assert.Equal(t, "invalid_description", domErr.Type)
	})

	t.Run("zero amount is rejected", func(t *testing.T) {
		zeroMoney := sharedDomain.NewMoneyFromMinorUnits(0, "XOF")
		_, err := domain.NewLedgerAdjustment(
			tenantID, actorID, accountID, "owner", zeroMoney,
			domain.LedgerEntryTypeCredit,
			"Correction for data entry error test", // ≥ 20 chars
			domain.AdjustmentReasonDataEntryError,
		)
		require.Error(t, err)
		domErr, ok := err.(*sharedDomain.DomainError)
		require.True(t, ok)
		assert.Equal(t, "invalid_amount", domErr.Type)
	})

	t.Run("negative amount is rejected", func(t *testing.T) {
		negMoney := sharedDomain.NewMoneyFromMinorUnits(-5000, "XOF")
		_, err := domain.NewLedgerAdjustment(
			tenantID, actorID, accountID, "agency", negMoney,
			domain.LedgerEntryTypeDebit,
			"Negative amount should be rejected here", // ≥ 20 chars
			domain.AdjustmentReasonOther,
		)
		require.Error(t, err)
	})

	t.Run("invalid account type is rejected", func(t *testing.T) {
		_, err := domain.NewLedgerAdjustment(
			tenantID, actorID, accountID, "investor", money, // "investor" is invalid
			domain.LedgerEntryTypeCredit,
			"Correction for data entry error account", // ≥ 20 chars
			domain.AdjustmentReasonDataEntryError,
		)
		require.Error(t, err)
	})
}

func TestLedgerAdjustment_Submit(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	accountID := sharedDomain.NewID()
	counterID := sharedDomain.NewID()
	counterType := "agency"
	money := sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")

	newAdj := func() *domain.LedgerAdjustment {
		adj, err := domain.NewLedgerAdjustment(
			tenantID, actorID, accountID, "owner", money,
			domain.LedgerEntryTypeCredit,
			"Correction for data entry error 2024",
			domain.AdjustmentReasonDataEntryError,
		)
		require.NoError(t, err)
		adj.CounterpartyAccountID = &counterID
		adj.CounterpartyAccountType = &counterType
		adj.AttachDocument(sharedDomain.NewID())
		return adj
	}

	t.Run("submit with doc and counterparty succeeds", func(t *testing.T) {
		adj := newAdj()
		err := adj.Submit(actorID)
		require.NoError(t, err)
		assert.Equal(t, domain.AdjustmentStatusPendingApproval, adj.Status)
	})

	t.Run("submit without supporting document fails", func(t *testing.T) {
		adj, err := domain.NewLedgerAdjustment(
			tenantID, actorID, accountID, "owner", money,
			domain.LedgerEntryTypeCredit,
			"Correction for data entry error 2024",
			domain.AdjustmentReasonDataEntryError,
		)
		require.NoError(t, err)
		adj.CounterpartyAccountID = &counterID
		adj.CounterpartyAccountType = &counterType
		// No document attached
		err = adj.Submit(actorID)
		require.Error(t, err)
		domErr, ok := err.(*sharedDomain.DomainError)
		require.True(t, ok)
		assert.Equal(t, "missing_supporting_documents", domErr.Type)
	})

	t.Run("submit without counterparty fails", func(t *testing.T) {
		adj, err := domain.NewLedgerAdjustment(
			tenantID, actorID, accountID, "owner", money,
			domain.LedgerEntryTypeCredit,
			"Correction for data entry error 2024",
			domain.AdjustmentReasonDataEntryError,
		)
		require.NoError(t, err)
		adj.AttachDocument(sharedDomain.NewID())
		// No counterparty set
		err = adj.Submit(actorID)
		require.Error(t, err)
		domErr, ok := err.(*sharedDomain.DomainError)
		require.True(t, ok)
		assert.Equal(t, "missing_counterparty", domErr.Type)
	})

	t.Run("submit from non-draft status fails", func(t *testing.T) {
		adj := newAdj()
		require.NoError(t, adj.Submit(actorID))
		// Attempt to submit again
		err := adj.Submit(actorID)
		require.Error(t, err)
	})
}

func TestLedgerAdjustment_ApprovalFlow(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	approverID := sharedDomain.NewID()
	secondApproverID := sharedDomain.NewID()
	accountID := sharedDomain.NewID()
	counterID := sharedDomain.NewID()
	counterType := "agency"
	money := sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")

	newPendingAdj := func() *domain.LedgerAdjustment {
		adj, err := domain.NewLedgerAdjustment(
			tenantID, actorID, accountID, "owner", money,
			domain.LedgerEntryTypeCredit,
			"Correction for data entry error 2024",
			domain.AdjustmentReasonDataEntryError,
		)
		require.NoError(t, err)
		adj.CounterpartyAccountID = &counterID
		adj.CounterpartyAccountType = &counterType
		adj.AttachDocument(sharedDomain.NewID())
		require.NoError(t, adj.Submit(actorID))
		return adj
	}

	t.Run("first approve succeeds", func(t *testing.T) {
		adj := newPendingAdj()
		err := adj.FirstApprove(approverID)
		require.NoError(t, err)
		assert.Equal(t, domain.AdjustmentStatusApproved, adj.Status)
		require.NotNil(t, adj.ApprovedBy)
		assert.Equal(t, approverID, *adj.ApprovedBy)
	})

	t.Run("first approve from wrong state fails", func(t *testing.T) {
		adj, err := domain.NewLedgerAdjustment(
			tenantID, actorID, accountID, "owner", money,
			domain.LedgerEntryTypeCredit,
			"Correction for data entry error 2024",
			domain.AdjustmentReasonDataEntryError,
		)
		require.NoError(t, err)
		// Still in draft — not pending
		err = adj.FirstApprove(approverID)
		require.Error(t, err)
	})

	t.Run("second approver must be different user", func(t *testing.T) {
		adj := newPendingAdj()
		require.NoError(t, adj.FirstApprove(approverID))
		// Same user attempts second approval
		err := adj.SecondApprove(approverID)
		require.Error(t, err)
		domErr, ok := err.(*sharedDomain.DomainError)
		require.True(t, ok)
		assert.Equal(t, "same_approver", domErr.Type)
	})

	t.Run("valid second approval succeeds", func(t *testing.T) {
		adj := newPendingAdj()
		require.NoError(t, adj.FirstApprove(approverID))
		err := adj.SecondApprove(secondApproverID)
		require.NoError(t, err)
		require.NotNil(t, adj.SecondApproverID)
		assert.Equal(t, secondApproverID, *adj.SecondApproverID)
	})

	t.Run("second approve can only happen once", func(t *testing.T) {
		adj := newPendingAdj()
		require.NoError(t, adj.FirstApprove(approverID))
		require.NoError(t, adj.SecondApprove(secondApproverID))
		// Attempt another second approval
		thirdUser := sharedDomain.NewID()
		err := adj.SecondApprove(thirdUser)
		require.Error(t, err)
		domErr, ok := err.(*sharedDomain.DomainError)
		require.True(t, ok)
		assert.Equal(t, "already_second_approved", domErr.Type)
	})
}

func TestLedgerAdjustment_Reject(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	rejecterID := sharedDomain.NewID()
	accountID := sharedDomain.NewID()
	counterID := sharedDomain.NewID()
	counterType := "agency"
	money := sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF")

	newPendingAdj := func() *domain.LedgerAdjustment {
		adj, err := domain.NewLedgerAdjustment(
			tenantID, actorID, accountID, "owner", money,
			domain.LedgerEntryTypeCredit,
			"Correction for data entry error 2024",
			domain.AdjustmentReasonDataEntryError,
		)
		require.NoError(t, err)
		adj.CounterpartyAccountID = &counterID
		adj.CounterpartyAccountType = &counterType
		adj.AttachDocument(sharedDomain.NewID())
		require.NoError(t, adj.Submit(actorID))
		return adj
	}

	t.Run("rejection with valid reason succeeds", func(t *testing.T) {
		adj := newPendingAdj()
		err := adj.Reject(rejecterID, "Duplicate entry found in records")
		require.NoError(t, err)
		assert.Equal(t, domain.AdjustmentStatusRejected, adj.Status)
	})

	t.Run("rejection reason too short fails", func(t *testing.T) {
		adj := newPendingAdj()
		err := adj.Reject(rejecterID, "too short") // < 10 chars
		require.Error(t, err)
		domErr, ok := err.(*sharedDomain.DomainError)
		require.True(t, ok)
		assert.Equal(t, "invalid_rejection_reason", domErr.Type)
	})

	t.Run("cannot reject a posted adjustment", func(t *testing.T) {
		adj := newPendingAdj()
		require.NoError(t, adj.FirstApprove(sharedDomain.NewID()))
		txID := sharedDomain.NewID()
		require.NoError(t, adj.MarkPosted(txID, actorID))
		err := adj.Reject(rejecterID, "Trying to reject a posted adjustment")
		require.Error(t, err)
	})
}

func TestLedgerAdjustment_MarkPostedAndReverse(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	approverID := sharedDomain.NewID()
	reverserID := sharedDomain.NewID()
	accountID := sharedDomain.NewID()
	counterID := sharedDomain.NewID()
	counterType := "agency"
	money := sharedDomain.NewMoneyFromMinorUnits(75_000, "XOF")
	txID := sharedDomain.NewID()

	newApprovedAdj := func() *domain.LedgerAdjustment {
		adj, err := domain.NewLedgerAdjustment(
			tenantID, actorID, accountID, "owner", money,
			domain.LedgerEntryTypeCredit,
			"Correction for data entry error 2024",
			domain.AdjustmentReasonDataEntryError,
		)
		require.NoError(t, err)
		adj.CounterpartyAccountID = &counterID
		adj.CounterpartyAccountType = &counterType
		adj.AttachDocument(sharedDomain.NewID())
		require.NoError(t, adj.Submit(actorID))
		require.NoError(t, adj.FirstApprove(approverID))
		return adj
	}

	t.Run("MarkPosted transitions to posted", func(t *testing.T) {
		adj := newApprovedAdj()
		err := adj.MarkPosted(txID, actorID)
		require.NoError(t, err)
		assert.Equal(t, domain.AdjustmentStatusPosted, adj.Status)
		require.NotNil(t, adj.PostedTransactionID)
		assert.Equal(t, txID, *adj.PostedTransactionID)
	})

	t.Run("MarkPosted from non-approved state fails", func(t *testing.T) {
		adj := newApprovedAdj()
		require.NoError(t, adj.Reject(approverID, "Changed my mind about this adjustment"))
		err := adj.MarkPosted(txID, actorID)
		require.Error(t, err)
	})

	t.Run("Reverse transitions posted → reversed", func(t *testing.T) {
		adj := newApprovedAdj()
		require.NoError(t, adj.MarkPosted(txID, actorID))
		err := adj.Reverse(reverserID)
		require.NoError(t, err)
		assert.Equal(t, domain.AdjustmentStatusReversed, adj.Status)
		require.NotNil(t, adj.ReversedBy)
		assert.Equal(t, reverserID, *adj.ReversedBy)
	})

	t.Run("Reverse non-posted fails", func(t *testing.T) {
		adj := newApprovedAdj()
		err := adj.Reverse(reverserID) // still approved, not posted
		require.Error(t, err)
	})
}

func TestLedgerAdjustment_AttachDocument(t *testing.T) {
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	accountID := sharedDomain.NewID()
	money := sharedDomain.NewMoneyFromMinorUnits(10_000, "XOF")

	adj, err := domain.NewLedgerAdjustment(
		tenantID, actorID, accountID, "renter", money,
		domain.LedgerEntryTypeCharge,
		"Renter charge correction for billing error",
		domain.AdjustmentReasonDataEntryError,
	)
	require.NoError(t, err)

	doc1 := sharedDomain.NewID()
	doc2 := sharedDomain.NewID()

	adj.AttachDocument(doc1)
	assert.Len(t, adj.SupportingDocumentIDs, 1)

	// Duplicate — should be idempotent.
	adj.AttachDocument(doc1)
	assert.Len(t, adj.SupportingDocumentIDs, 1)

	adj.AttachDocument(doc2)
	assert.Len(t, adj.SupportingDocumentIDs, 2)
}
