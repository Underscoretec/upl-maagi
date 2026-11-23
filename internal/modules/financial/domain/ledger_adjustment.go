package domain

import (
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// AdjustmentReason classifies the business motive for a ledger adjustment.
type AdjustmentReason string

const (
	AdjustmentReasonDataEntryError      AdjustmentReason = "data_entry_error"
	AdjustmentReasonLegalSettlement     AdjustmentReason = "legal_settlement"
	AdjustmentReasonMigrationCorrection AdjustmentReason = "migration_correction"
	AdjustmentReasonBankReconciliation  AdjustmentReason = "bank_reconciliation"
	AdjustmentReasonOther               AdjustmentReason = "other"
)

// AdjustmentStatus tracks the lifecycle of a LedgerAdjustment.
type AdjustmentStatus string

const (
	AdjustmentStatusDraft           AdjustmentStatus = "draft"
	AdjustmentStatusPendingApproval AdjustmentStatus = "pending_approval"
	AdjustmentStatusApproved        AdjustmentStatus = "approved"
	AdjustmentStatusRejected        AdjustmentStatus = "rejected"
	AdjustmentStatusPosted          AdjustmentStatus = "posted"
	AdjustmentStatusReversed        AdjustmentStatus = "reversed"
)

// LedgerAdjustment is the approvable, reversible escape hatch for corrections to the
// read-only financial.ledger_entries table.
//
// Phase 2b principle: no UI-driven code may write to financial.ledger_entries
// except through LedgerService (automated posting) or this aggregate (human corrections).
//
// Table: financial.ledger_adjustments
type LedgerAdjustment struct {
	sharedDomain.AggregateRoot

	// Target account — the primary account that receives the correction.
	TargetAccountID   sharedDomain.ID `json:"target_account_id"`
	TargetAccountType string          `json:"target_account_type"` // renter|owner|agency|vendor

	// Counterparty account — the other side of the balanced double-entry.
	// Both counterparty fields must be provided together.
	CounterpartyAccountID   *sharedDomain.ID `json:"counterparty_account_id,omitempty"`
	CounterpartyAccountType *string          `json:"counterparty_account_type,omitempty"`

	// Financial details.
	Amount    sharedDomain.Money `json:"amount"`
	EntryType LedgerEntryType    `json:"entry_type"`

	// Description must be at least 20 characters to ensure adequate documentation.
	Description string `json:"description"`

	// Traceability.
	Reason                AdjustmentReason  `json:"reason"`
	ReferencedEntryID     *sharedDomain.ID  `json:"referenced_entry_id,omitempty"`
	SupportingDocumentIDs []sharedDomain.ID `json:"supporting_document_ids"`

	// Lifecycle.
	Status    AdjustmentStatus `json:"status"`
	CreatedBy sharedDomain.ID  `json:"created_by"`

	// First approval.
	ApprovedBy *sharedDomain.ID `json:"approved_by,omitempty"`
	ApprovedAt *time.Time       `json:"approved_at,omitempty"`

	// Four-eyes second approval.
	SecondApproverID *sharedDomain.ID `json:"second_approver_id,omitempty"`
	SecondApprovedAt *time.Time       `json:"second_approved_at,omitempty"`

	// Rejection.
	RejectedBy      *sharedDomain.ID `json:"rejected_by,omitempty"`
	RejectedAt      *time.Time       `json:"rejected_at,omitempty"`
	RejectionReason string           `json:"rejection_reason,omitempty"`

	// Posting to the ledger.
	PostedAt            *time.Time       `json:"posted_at,omitempty"`
	PostedTransactionID *sharedDomain.ID `json:"posted_transaction_id,omitempty"`

	// Reversal chain.
	ReversedAt           *time.Time       `json:"reversed_at,omitempty"`
	ReversedBy           *sharedDomain.ID `json:"reversed_by,omitempty"`
	ReversesAdjustmentID *sharedDomain.ID `json:"reverses_adjustment_id,omitempty"`
}

// TableName returns the GORM table name.
func (LedgerAdjustment) TableName() string {
	return "financial.ledger_adjustments"
}

// NewLedgerAdjustment creates a new LedgerAdjustment in draft status.
//
// Validations at construction time:
//   - description must be at least 20 characters
//   - amount must be greater than zero
//
// Supporting documents and counterparty are validated at Submit time, not here,
// because they may be added after initial creation.
func NewLedgerAdjustment(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	targetAccountID sharedDomain.ID,
	targetAccountType string,
	amount sharedDomain.Money,
	entryType LedgerEntryType,
	description string,
	reason AdjustmentReason,
) (*LedgerAdjustment, error) {
	if len(description) < 20 {
		return nil, sharedDomain.NewDomainError(
			"invalid_description",
			"description must be at least 20 characters",
		)
	}
	if amount.Amount <= 0 {
		return nil, sharedDomain.NewDomainError(
			"invalid_amount",
			"amount must be greater than zero",
		)
	}
	if !isValidTargetAccountType(targetAccountType) {
		return nil, sharedDomain.NewDomainError(
			"invalid_target_account_type",
			"target_account_type must be one of: renter, owner, agency, vendor",
		)
	}
	if !isValidAdjustmentReason(reason) {
		return nil, sharedDomain.NewDomainError(
			"invalid_reason",
			"reason must be one of: data_entry_error, legal_settlement, migration_correction, bank_reconciliation, other",
		)
	}

	adj := &LedgerAdjustment{
		AggregateRoot:         sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		TargetAccountID:       targetAccountID,
		TargetAccountType:     targetAccountType,
		Amount:                amount,
		EntryType:             entryType,
		Description:           description,
		Reason:                reason,
		Status:                AdjustmentStatusDraft,
		CreatedBy:             createdBy,
		SupportingDocumentIDs: []sharedDomain.ID{},
	}

	adj.AddEvent(NewLedgerAdjustmentCreatedEvent(adj, createdBy))
	return adj, nil
}

// AttachDocument appends a supporting document ID. Idempotent — duplicate IDs are ignored.
func (a *LedgerAdjustment) AttachDocument(documentID sharedDomain.ID) {
	for _, id := range a.SupportingDocumentIDs {
		if id == documentID {
			return
		}
	}
	a.SupportingDocumentIDs = append(a.SupportingDocumentIDs, documentID)
}

// Submit transitions the adjustment from draft to pending_approval.
//
// Pre-conditions:
//   - status must be draft
//   - at least one supporting document must be attached
//   - counterparty account must be set (adjustments must always be balanced)
func (a *LedgerAdjustment) Submit(actorID sharedDomain.ID) error {
	if a.Status != AdjustmentStatusDraft {
		return sharedDomain.NewDomainError(
			"invalid_transition",
			"only a draft adjustment can be submitted",
		)
	}
	if len(a.SupportingDocumentIDs) == 0 {
		return sharedDomain.NewDomainError(
			"missing_supporting_documents",
			"at least one supporting document must be attached before submission",
		)
	}
	if a.CounterpartyAccountID == nil || a.CounterpartyAccountType == nil {
		return sharedDomain.NewDomainError(
			"missing_counterparty",
			"counterparty account must be set before submission — all adjustments must be balanced",
		)
	}

	a.Status = AdjustmentStatusPendingApproval
	a.AddEvent(NewLedgerAdjustmentSubmittedEvent(a, actorID))
	return nil
}

// FirstApprove transitions the adjustment from pending_approval to approved.
func (a *LedgerAdjustment) FirstApprove(approverID sharedDomain.ID) error {
	if a.Status != AdjustmentStatusPendingApproval {
		return sharedDomain.NewDomainError(
			"invalid_transition",
			"only a pending_approval adjustment can be approved",
		)
	}

	now := time.Now().UTC()
	a.Status = AdjustmentStatusApproved
	a.ApprovedBy = &approverID
	a.ApprovedAt = &now
	a.AddEvent(NewLedgerAdjustmentApprovedEvent(a, approverID))
	return nil
}

// SecondApprove records the second-approver sign-off for high-value adjustments.
// The second approver must be a different user from the first approver.
func (a *LedgerAdjustment) SecondApprove(approverID sharedDomain.ID) error {
	if a.Status != AdjustmentStatusApproved {
		return sharedDomain.NewDomainError(
			"invalid_transition",
			"second approval requires the adjustment to already be approved (first approval done)",
		)
	}
	if a.SecondApproverID != nil {
		return sharedDomain.NewDomainError(
			"already_second_approved",
			"this adjustment has already received a second approval",
		)
	}
	if a.ApprovedBy != nil && *a.ApprovedBy == approverID {
		return sharedDomain.NewDomainError(
			"same_approver",
			"second approver must be a different user than the first approver",
		)
	}

	now := time.Now().UTC()
	a.SecondApproverID = &approverID
	a.SecondApprovedAt = &now
	return nil
}

// Reject transitions the adjustment from any non-terminal state to rejected.
// Requires a reason of at least 10 characters.
func (a *LedgerAdjustment) Reject(rejecterID sharedDomain.ID, reason string) error {
	if a.Status == AdjustmentStatusPosted ||
		a.Status == AdjustmentStatusReversed ||
		a.Status == AdjustmentStatusRejected {
		return sharedDomain.NewDomainError(
			"invalid_transition",
			"cannot reject an adjustment that is already posted, reversed, or rejected",
		)
	}
	if len(reason) < 10 {
		return sharedDomain.NewDomainError(
			"invalid_rejection_reason",
			"rejection reason must be at least 10 characters",
		)
	}

	now := time.Now().UTC()
	a.Status = AdjustmentStatusRejected
	a.RejectedBy = &rejecterID
	a.RejectedAt = &now
	a.RejectionReason = reason
	a.AddEvent(NewLedgerAdjustmentRejectedEvent(a, rejecterID))
	return nil
}

// MarkPosted transitions the adjustment to posted and records the ledger transaction ID.
func (a *LedgerAdjustment) MarkPosted(txnID sharedDomain.ID, actorID sharedDomain.ID) error {
	if a.Status != AdjustmentStatusApproved {
		return sharedDomain.NewDomainError(
			"invalid_transition",
			"only an approved adjustment can be posted to the ledger",
		)
	}

	now := time.Now().UTC()
	a.Status = AdjustmentStatusPosted
	a.PostedAt = &now
	a.PostedTransactionID = &txnID
	a.AddEvent(NewLedgerAdjustmentPostedEvent(a, actorID))
	return nil
}

// Reverse transitions the adjustment from posted to reversed.
func (a *LedgerAdjustment) Reverse(reverserID sharedDomain.ID) error {
	if a.Status != AdjustmentStatusPosted {
		return sharedDomain.NewDomainError(
			"invalid_transition",
			"only a posted adjustment can be reversed",
		)
	}

	now := time.Now().UTC()
	a.Status = AdjustmentStatusReversed
	a.ReversedAt = &now
	a.ReversedBy = &reverserID
	a.AddEvent(NewLedgerAdjustmentReversedEvent(a, reverserID))
	return nil
}

// isValidTargetAccountType checks if the given string is a valid account type.
func isValidTargetAccountType(t string) bool {
	switch t {
	case string(AccountTypeRenter), string(AccountTypeOwner), string(AccountTypeAgency), string(AccountTypeVendor):
		return true
	}
	return false
}

// isValidAdjustmentReason checks if the given reason is a valid enum value.
func isValidAdjustmentReason(r AdjustmentReason) bool {
	switch r {
	case AdjustmentReasonDataEntryError,
		AdjustmentReasonLegalSettlement,
		AdjustmentReasonMigrationCorrection,
		AdjustmentReasonBankReconciliation,
		AdjustmentReasonOther:
		return true
	}
	return false
}
