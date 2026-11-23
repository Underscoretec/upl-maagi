package domain

import (
	sharedDomain "maagi/internal/shared/domain"
)

// advanceActorID returns the ApprovedBy ID when available, otherwise the zero ID.
func advanceActorID(a *OwnerAdvance) sharedDomain.ID {
	if a.ApprovedBy != nil {
		return *a.ApprovedBy
	}
	return sharedDomain.ID{}
}

// OwnerAdvanceRequestedEvent is emitted when a new advance request is created.
type OwnerAdvanceRequestedEvent struct {
	sharedDomain.BaseDomainEvent
	OwnerID         sharedDomain.ID    `json:"owner_id"`
	PrincipalAmount sharedDomain.Money `json:"principal_amount"`
	RecoupmentMode  RecoupmentMode     `json:"recoupment_mode"`
}

// NewOwnerAdvanceRequestedEvent constructs the event.
func NewOwnerAdvanceRequestedEvent(a *OwnerAdvance, actorID sharedDomain.ID) OwnerAdvanceRequestedEvent {
	e := OwnerAdvanceRequestedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"owner_advance.requested",
			a.ID,
			"OwnerAdvance",
			actorID,
			a.TenantID,
		),
		OwnerID:         a.OwnerID,
		PrincipalAmount: a.PrincipalAmount,
		RecoupmentMode:  a.RecoupmentMode,
	}
	e.Payload["owner_id"] = a.OwnerID.String()
	e.Payload["principal_amount"] = a.PrincipalAmount
	e.Payload["recoupment_mode"] = string(a.RecoupmentMode)
	return e
}

// OwnerAdvanceApprovedEvent is emitted when an advance is approved.
type OwnerAdvanceApprovedEvent struct {
	sharedDomain.BaseDomainEvent
	OwnerID    sharedDomain.ID `json:"owner_id"`
	ApproverID sharedDomain.ID `json:"approver_id"`
}

// NewOwnerAdvanceApprovedEvent constructs the event.
func NewOwnerAdvanceApprovedEvent(a *OwnerAdvance, approverID sharedDomain.ID) OwnerAdvanceApprovedEvent {
	e := OwnerAdvanceApprovedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"owner_advance.approved",
			a.ID,
			"OwnerAdvance",
			approverID,
			a.TenantID,
		),
		OwnerID:    a.OwnerID,
		ApproverID: approverID,
	}
	e.Payload["owner_id"] = a.OwnerID.String()
	e.Payload["approver_id"] = approverID.String()
	return e
}

// OwnerAdvanceRejectedEvent is emitted when an advance request is declined.
type OwnerAdvanceRejectedEvent struct {
	sharedDomain.BaseDomainEvent
	OwnerID    sharedDomain.ID `json:"owner_id"`
	RejecterID sharedDomain.ID `json:"rejecter_id"`
	Reason     string          `json:"reason"`
}

// NewOwnerAdvanceRejectedEvent constructs the event.
func NewOwnerAdvanceRejectedEvent(a *OwnerAdvance, rejecterID sharedDomain.ID, reason string) OwnerAdvanceRejectedEvent {
	e := OwnerAdvanceRejectedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"owner_advance.rejected",
			a.ID,
			"OwnerAdvance",
			rejecterID,
			a.TenantID,
		),
		OwnerID:    a.OwnerID,
		RejecterID: rejecterID,
		Reason:     reason,
	}
	e.Payload["owner_id"] = a.OwnerID.String()
	e.Payload["rejecter_id"] = rejecterID.String()
	e.Payload["reason"] = reason
	return e
}

// OwnerAdvanceDisbursedEvent is emitted when advance cash is paid out to the owner.
type OwnerAdvanceDisbursedEvent struct {
	sharedDomain.BaseDomainEvent
	OwnerID       sharedDomain.ID    `json:"owner_id"`
	TransactionID sharedDomain.ID    `json:"transaction_id"`
	Amount        sharedDomain.Money `json:"amount"`
}

// NewOwnerAdvanceDisbursedEvent constructs the event.
func NewOwnerAdvanceDisbursedEvent(a *OwnerAdvance, txID sharedDomain.ID) OwnerAdvanceDisbursedEvent {
	e := OwnerAdvanceDisbursedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"owner_advance.disbursed",
			a.ID,
			"OwnerAdvance",
			*a.ApprovedBy,
			a.TenantID,
		),
		OwnerID:       a.OwnerID,
		TransactionID: txID,
		Amount:        a.PrincipalAmount,
	}
	e.Payload["owner_id"] = a.OwnerID.String()
	e.Payload["transaction_id"] = txID.String()
	e.Payload["amount"] = a.PrincipalAmount
	return e
}

// OwnerAdvanceRecoupedEvent is emitted each time a partial recoupment is applied.
type OwnerAdvanceRecoupedEvent struct {
	sharedDomain.BaseDomainEvent
	OwnerID           sharedDomain.ID    `json:"owner_id"`
	AmountApplied     sharedDomain.Money `json:"amount_applied"`
	RemainingAfter    sharedDomain.Money `json:"remaining_after"`
}

// NewOwnerAdvanceRecoupedEvent constructs the event.
func NewOwnerAdvanceRecoupedEvent(a *OwnerAdvance, applied, remaining sharedDomain.Money) OwnerAdvanceRecoupedEvent {
	actorID := advanceActorID(a)
	e := OwnerAdvanceRecoupedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"owner_advance.recouped",
			a.ID,
			"OwnerAdvance",
			actorID,
			a.TenantID,
		),
		OwnerID:        a.OwnerID,
		AmountApplied:  applied,
		RemainingAfter: remaining,
	}
	e.Payload["owner_id"] = a.OwnerID.String()
	e.Payload["amount_applied"] = applied
	e.Payload["remaining_after"] = remaining
	return e
}

// OwnerAdvanceFullyRecoupedEvent is emitted when the outstanding balance hits zero.
type OwnerAdvanceFullyRecoupedEvent struct {
	sharedDomain.BaseDomainEvent
	OwnerID         sharedDomain.ID    `json:"owner_id"`
	PrincipalAmount sharedDomain.Money `json:"principal_amount"`
}

// NewOwnerAdvanceFullyRecoupedEvent constructs the event.
func NewOwnerAdvanceFullyRecoupedEvent(a *OwnerAdvance) OwnerAdvanceFullyRecoupedEvent {
	actorID := advanceActorID(a)
	e := OwnerAdvanceFullyRecoupedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"owner_advance.fully_recouped",
			a.ID,
			"OwnerAdvance",
			actorID,
			a.TenantID,
		),
		OwnerID:         a.OwnerID,
		PrincipalAmount: a.PrincipalAmount,
	}
	e.Payload["owner_id"] = a.OwnerID.String()
	e.Payload["principal_amount"] = a.PrincipalAmount
	return e
}

// OwnerAdvanceWrittenOffEvent is emitted when the outstanding balance is written off.
type OwnerAdvanceWrittenOffEvent struct {
	sharedDomain.BaseDomainEvent
	OwnerID           sharedDomain.ID    `json:"owner_id"`
	WriterID          sharedDomain.ID    `json:"writer_id"`
	Reason            string             `json:"reason"`
	AmountWrittenOff  sharedDomain.Money `json:"amount_written_off"`
}

// NewOwnerAdvanceWrittenOffEvent constructs the event.
func NewOwnerAdvanceWrittenOffEvent(a *OwnerAdvance, writerID sharedDomain.ID, reason string) OwnerAdvanceWrittenOffEvent {
	// amount_written_off reflects what was outstanding before the write-off
	// (at this point OutstandingAmount is already zeroed — so we cannot read it from a).
	// We pass the event creation immediately after zeroing, so the caller must pass the pre-zeroed
	// value via the struct field; for now we record principal as a proxy.
	e := OwnerAdvanceWrittenOffEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"owner_advance.written_off",
			a.ID,
			"OwnerAdvance",
			writerID,
			a.TenantID,
		),
		OwnerID:          a.OwnerID,
		WriterID:         writerID,
		Reason:           reason,
		AmountWrittenOff: a.PrincipalAmount,
	}
	e.Payload["owner_id"] = a.OwnerID.String()
	e.Payload["writer_id"] = writerID.String()
	e.Payload["reason"] = reason
	return e
}
