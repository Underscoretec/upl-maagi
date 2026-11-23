package domain

import (
	sharedDomain "maagi/internal/shared/domain"
)

// LedgerAdjustmentCreatedEvent is emitted when a new adjustment is created in draft.
type LedgerAdjustmentCreatedEvent struct {
	sharedDomain.BaseDomainEvent
	TargetAccountID   sharedDomain.ID `json:"target_account_id"`
	TargetAccountType string          `json:"target_account_type"`
	Amount            sharedDomain.Money `json:"amount"`
	Reason            AdjustmentReason   `json:"reason"`
}

// NewLedgerAdjustmentCreatedEvent constructs the event from an aggregate.
func NewLedgerAdjustmentCreatedEvent(adj *LedgerAdjustment, actorID sharedDomain.ID) LedgerAdjustmentCreatedEvent {
	e := LedgerAdjustmentCreatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"ledger_adjustment.created",
			adj.ID,
			"LedgerAdjustment",
			actorID,
			adj.TenantID,
		),
		TargetAccountID:   adj.TargetAccountID,
		TargetAccountType: adj.TargetAccountType,
		Amount:            adj.Amount,
		Reason:            adj.Reason,
	}
	e.Payload["target_account_id"] = adj.TargetAccountID.String()
	e.Payload["target_account_type"] = adj.TargetAccountType
	e.Payload["amount"] = adj.Amount
	e.Payload["reason"] = string(adj.Reason)
	return e
}

// LedgerAdjustmentSubmittedEvent is emitted when an adjustment moves to pending_approval.
type LedgerAdjustmentSubmittedEvent struct {
	sharedDomain.BaseDomainEvent
	Amount sharedDomain.Money `json:"amount"`
}

// NewLedgerAdjustmentSubmittedEvent constructs the event from an aggregate.
func NewLedgerAdjustmentSubmittedEvent(adj *LedgerAdjustment, actorID sharedDomain.ID) LedgerAdjustmentSubmittedEvent {
	e := LedgerAdjustmentSubmittedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"ledger_adjustment.submitted",
			adj.ID,
			"LedgerAdjustment",
			actorID,
			adj.TenantID,
		),
		Amount: adj.Amount,
	}
	e.Payload["amount"] = adj.Amount
	e.Payload["supporting_doc_count"] = len(adj.SupportingDocumentIDs)
	return e
}

// LedgerAdjustmentApprovedEvent is emitted when a first approver approves the adjustment.
type LedgerAdjustmentApprovedEvent struct {
	sharedDomain.BaseDomainEvent
	ApproverID sharedDomain.ID    `json:"approver_id"`
	Amount     sharedDomain.Money `json:"amount"`
}

// NewLedgerAdjustmentApprovedEvent constructs the event from an aggregate.
func NewLedgerAdjustmentApprovedEvent(adj *LedgerAdjustment, approverID sharedDomain.ID) LedgerAdjustmentApprovedEvent {
	e := LedgerAdjustmentApprovedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"ledger_adjustment.approved",
			adj.ID,
			"LedgerAdjustment",
			approverID,
			adj.TenantID,
		),
		ApproverID: approverID,
		Amount:     adj.Amount,
	}
	e.Payload["approver_id"] = approverID.String()
	e.Payload["amount"] = adj.Amount
	return e
}

// LedgerAdjustmentRejectedEvent is emitted when an adjustment is rejected.
type LedgerAdjustmentRejectedEvent struct {
	sharedDomain.BaseDomainEvent
	RejecterID      sharedDomain.ID `json:"rejecter_id"`
	RejectionReason string          `json:"rejection_reason"`
}

// NewLedgerAdjustmentRejectedEvent constructs the event from an aggregate.
func NewLedgerAdjustmentRejectedEvent(adj *LedgerAdjustment, rejecterID sharedDomain.ID) LedgerAdjustmentRejectedEvent {
	e := LedgerAdjustmentRejectedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"ledger_adjustment.rejected",
			adj.ID,
			"LedgerAdjustment",
			rejecterID,
			adj.TenantID,
		),
		RejecterID:      rejecterID,
		RejectionReason: adj.RejectionReason,
	}
	e.Payload["rejecter_id"] = rejecterID.String()
	e.Payload["rejection_reason"] = adj.RejectionReason
	return e
}

// LedgerAdjustmentPostedEvent is emitted when an adjustment is posted to the ledger.
type LedgerAdjustmentPostedEvent struct {
	sharedDomain.BaseDomainEvent
	TransactionID sharedDomain.ID    `json:"transaction_id"`
	Amount        sharedDomain.Money `json:"amount"`
}

// NewLedgerAdjustmentPostedEvent constructs the event from an aggregate.
func NewLedgerAdjustmentPostedEvent(adj *LedgerAdjustment, actorID sharedDomain.ID) LedgerAdjustmentPostedEvent {
	txnID := sharedDomain.ID{}
	if adj.PostedTransactionID != nil {
		txnID = *adj.PostedTransactionID
	}
	e := LedgerAdjustmentPostedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"ledger_adjustment.posted",
			adj.ID,
			"LedgerAdjustment",
			actorID,
			adj.TenantID,
		),
		TransactionID: txnID,
		Amount:        adj.Amount,
	}
	e.Payload["transaction_id"] = txnID.String()
	e.Payload["amount"] = adj.Amount
	e.Payload["target_account_id"] = adj.TargetAccountID.String()
	e.Payload["target_account_type"] = adj.TargetAccountType
	return e
}

// LedgerAdjustmentReversedEvent is emitted when a posted adjustment is reversed.
type LedgerAdjustmentReversedEvent struct {
	sharedDomain.BaseDomainEvent
	ReverserID sharedDomain.ID    `json:"reverser_id"`
	Amount     sharedDomain.Money `json:"amount"`
}

// NewLedgerAdjustmentReversedEvent constructs the event from an aggregate.
func NewLedgerAdjustmentReversedEvent(adj *LedgerAdjustment, reverserID sharedDomain.ID) LedgerAdjustmentReversedEvent {
	e := LedgerAdjustmentReversedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"ledger_adjustment.reversed",
			adj.ID,
			"LedgerAdjustment",
			reverserID,
			adj.TenantID,
		),
		ReverserID: reverserID,
		Amount:     adj.Amount,
	}
	e.Payload["reverser_id"] = reverserID.String()
	e.Payload["amount"] = adj.Amount
	if adj.PostedTransactionID != nil {
		e.Payload["original_transaction_id"] = adj.PostedTransactionID.String()
	}
	return e
}
