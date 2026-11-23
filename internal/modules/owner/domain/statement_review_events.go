package domain

import (
	"maagi/internal/shared/domain"
)

// Phase 9 — owner statement review/finalize lifecycle event types
const (
	OwnerStatementOpenedForReviewEventType   = "owner.statement.opened_for_review"
	OwnerStatementFinalizedEventType         = "owner.statement.finalized"
	OwnerStatementSentLifecycleEventType     = "owner.statement.sent"
	OwnerStatementDiscardedEventType         = "owner.statement.discarded"
	OwnerStatementReopenedEventType          = "owner.statement.reopened"
	OwnerStatementLineItemDeferredEventType  = "owner.statement.line_item_deferred"
	OwnerStatementLineItemAnnotatedEventType = "owner.statement.line_item_annotated"

	// Wave 2.5 — statement supersede event type
	OwnerStatementSupersededEventType = "owner.statement.superseded"
)

// OwnerStatementOpenedForReviewEvent is fired when a draft statement is opened for review.
type OwnerStatementOpenedForReviewEvent struct {
	domain.BaseDomainEvent
	StatementID domain.ID `json:"statement_id"`
	OwnerID     domain.ID `json:"owner_id"`
	OpenedBy    domain.ID `json:"opened_by"`
}

func NewOwnerStatementOpenedForReviewEvent(
	statementID, ownerID, tenantID, openedBy domain.ID,
) OwnerStatementOpenedForReviewEvent {
	ev := OwnerStatementOpenedForReviewEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerStatementOpenedForReviewEventType, statementID, "owner_statement", openedBy, tenantID),
		StatementID:     statementID,
		OwnerID:         ownerID,
		OpenedBy:        openedBy,
	}
	ev.Payload["owner_id"] = ownerID.String()
	ev.Payload["opened_by"] = openedBy.String()
	return ev
}

// OwnerStatementFinalizedEvent is fired when a statement is finalized.
type OwnerStatementFinalizedEvent struct {
	domain.BaseDomainEvent
	StatementID domain.ID    `json:"statement_id"`
	OwnerID     domain.ID    `json:"owner_id"`
	FinalizedBy domain.ID    `json:"finalized_by"`
	AmountDue   domain.Money `json:"amount_due"`
}

func NewOwnerStatementFinalizedEvent(
	statementID, ownerID, tenantID, finalizedBy domain.ID,
	amountDue domain.Money,
) OwnerStatementFinalizedEvent {
	ev := OwnerStatementFinalizedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerStatementFinalizedEventType, statementID, "owner_statement", finalizedBy, tenantID),
		StatementID:     statementID,
		OwnerID:         ownerID,
		FinalizedBy:     finalizedBy,
		AmountDue:       amountDue,
	}
	ev.Payload["owner_id"] = ownerID.String()
	ev.Payload["finalized_by"] = finalizedBy.String()
	ev.Payload["amount_due"] = amountDue
	return ev
}

// OwnerStatementSentLifecycleEvent is fired when a finalized statement is marked sent.
type OwnerStatementSentLifecycleEvent struct {
	domain.BaseDomainEvent
	StatementID domain.ID `json:"statement_id"`
	OwnerID     domain.ID `json:"owner_id"`
	SentBy      domain.ID `json:"sent_by"`
}

func NewOwnerStatementSentLifecycleEvent(
	statementID, ownerID, tenantID, sentBy domain.ID,
) OwnerStatementSentLifecycleEvent {
	ev := OwnerStatementSentLifecycleEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerStatementSentLifecycleEventType, statementID, "owner_statement", sentBy, tenantID),
		StatementID:     statementID,
		OwnerID:         ownerID,
		SentBy:          sentBy,
	}
	ev.Payload["owner_id"] = ownerID.String()
	ev.Payload["sent_by"] = sentBy.String()
	return ev
}

// OwnerStatementDiscardedEvent is fired when a statement is discarded.
type OwnerStatementDiscardedEvent struct {
	domain.BaseDomainEvent
	StatementID domain.ID `json:"statement_id"`
	OwnerID     domain.ID `json:"owner_id"`
	DiscardedBy domain.ID `json:"discarded_by"`
	Reason      string    `json:"reason"`
}

func NewOwnerStatementDiscardedEvent(
	statementID, ownerID, tenantID, discardedBy domain.ID,
	reason string,
) OwnerStatementDiscardedEvent {
	ev := OwnerStatementDiscardedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerStatementDiscardedEventType, statementID, "owner_statement", discardedBy, tenantID),
		StatementID:     statementID,
		OwnerID:         ownerID,
		DiscardedBy:     discardedBy,
		Reason:          reason,
	}
	ev.Payload["owner_id"] = ownerID.String()
	ev.Payload["discarded_by"] = discardedBy.String()
	ev.Payload["reason"] = reason
	return ev
}

// OwnerStatementReopenedEvent is fired when a sent statement is reopened.
type OwnerStatementReopenedEvent struct {
	domain.BaseDomainEvent
	StatementID domain.ID `json:"statement_id"`
	OwnerID     domain.ID `json:"owner_id"`
	ReopenedBy  domain.ID `json:"reopened_by"`
	Reason      string    `json:"reason"`
}

func NewOwnerStatementReopenedEvent(
	statementID, ownerID, tenantID, reopenedBy domain.ID,
	reason string,
) OwnerStatementReopenedEvent {
	ev := OwnerStatementReopenedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerStatementReopenedEventType, statementID, "owner_statement", reopenedBy, tenantID),
		StatementID:     statementID,
		OwnerID:         ownerID,
		ReopenedBy:      reopenedBy,
		Reason:          reason,
	}
	ev.Payload["owner_id"] = ownerID.String()
	ev.Payload["reopened_by"] = reopenedBy.String()
	ev.Payload["reason"] = reason
	return ev
}

// OwnerStatementLineItemDeferredEvent is fired when a ledger entry is deferred from the statement.
type OwnerStatementLineItemDeferredEvent struct {
	domain.BaseDomainEvent
	StatementID   domain.ID `json:"statement_id"`
	OwnerID       domain.ID `json:"owner_id"`
	LedgerEntryID domain.ID `json:"ledger_entry_id"`
	Reason        string    `json:"reason"`
}

func NewOwnerStatementLineItemDeferredEvent(
	statementID, ownerID, tenantID, ledgerEntryID domain.ID,
	reason string,
) OwnerStatementLineItemDeferredEvent {
	ev := OwnerStatementLineItemDeferredEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerStatementLineItemDeferredEventType, statementID, "owner_statement", ownerID, tenantID),
		StatementID:     statementID,
		OwnerID:         ownerID,
		LedgerEntryID:   ledgerEntryID,
		Reason:          reason,
	}
	ev.Payload["owner_id"] = ownerID.String()
	ev.Payload["ledger_entry_id"] = ledgerEntryID.String()
	ev.Payload["reason"] = reason
	return ev
}

// OwnerStatementLineItemAnnotatedEvent is fired when a note is added to a ledger entry.
type OwnerStatementLineItemAnnotatedEvent struct {
	domain.BaseDomainEvent
	StatementID   domain.ID `json:"statement_id"`
	OwnerID       domain.ID `json:"owner_id"`
	LedgerEntryID domain.ID `json:"ledger_entry_id"`
	Note          string    `json:"note"`
}

func NewOwnerStatementLineItemAnnotatedEvent(
	statementID, ownerID, tenantID, ledgerEntryID domain.ID,
	note string,
) OwnerStatementLineItemAnnotatedEvent {
	ev := OwnerStatementLineItemAnnotatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerStatementLineItemAnnotatedEventType, statementID, "owner_statement", ownerID, tenantID),
		StatementID:     statementID,
		OwnerID:         ownerID,
		LedgerEntryID:   ledgerEntryID,
		Note:            note,
	}
	ev.Payload["owner_id"] = ownerID.String()
	ev.Payload["ledger_entry_id"] = ledgerEntryID.String()
	ev.Payload["note"] = note
	return ev
}

// OwnerStatementSupersededEvent is fired when a statement is superseded by a corrected revision.
// Wave 2.5: emitted by OwnerStatement.Supersede, consumed by Wave 2's Reverse flow.
type OwnerStatementSupersededEvent struct {
	domain.BaseDomainEvent
	StatementID  domain.ID `json:"statement_id"`
	OwnerID      domain.ID `json:"owner_id"`
	SupersededBy domain.ID `json:"superseded_by"`
	Reason       string    `json:"reason"`
}

func NewOwnerStatementSupersededEvent(
	statementID, ownerID, tenantID, supersededBy domain.ID,
	reason string,
) OwnerStatementSupersededEvent {
	ev := OwnerStatementSupersededEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerStatementSupersededEventType, statementID, "owner_statement", supersededBy, tenantID),
		StatementID:     statementID,
		OwnerID:         ownerID,
		SupersededBy:    supersededBy,
		Reason:          reason,
	}
	ev.Payload["owner_id"] = ownerID.String()
	ev.Payload["superseded_by"] = supersededBy.String()
	ev.Payload["reason"] = reason
	return ev
}
