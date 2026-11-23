package domain

import (
	sharedDomain "maagi/internal/shared/domain"
)

// --- Renter Account Events ---

// RenterAccountOpenedEvent is emitted when a renter account is created.
type RenterAccountOpenedEvent struct {
	sharedDomain.BaseDomainEvent
	RenterID   sharedDomain.ID `json:"renter_id"`
	LeaseID    sharedDomain.ID `json:"lease_id"`
	PropertyID sharedDomain.ID `json:"property_id"`
}

func NewRenterAccountOpenedEvent(accountID, tenantID, createdBy, renterID, leaseID, propertyID sharedDomain.ID) RenterAccountOpenedEvent {
	event := RenterAccountOpenedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"account.renter.opened",
			accountID,
			"RenterAccount",
			createdBy,
			tenantID,
		),
		RenterID:   renterID,
		LeaseID:    leaseID,
		PropertyID: propertyID,
	}

	event.Payload["renter_id"] = renterID.String()
	event.Payload["lease_id"] = leaseID.String()
	event.Payload["property_id"] = propertyID.String()

	return event
}

// RenterAccountStatusChangedEvent is emitted when a renter account status changes.
type RenterAccountStatusChangedEvent struct {
	sharedDomain.BaseDomainEvent
	FromStatus string `json:"from_status"`
	ToStatus   string `json:"to_status"`
	Reason     string `json:"reason"`
}

func NewRenterAccountStatusChangedEvent(accountID, tenantID sharedDomain.ID, fromStatus, toStatus, reason string) RenterAccountStatusChangedEvent {
	event := RenterAccountStatusChangedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"account.renter.status_changed",
			accountID,
			"RenterAccount",
			sharedDomain.ID{},
			tenantID,
		),
		FromStatus: fromStatus,
		ToStatus:   toStatus,
		Reason:     reason,
	}

	event.Payload["from_status"] = fromStatus
	event.Payload["to_status"] = toStatus
	event.Payload["reason"] = reason

	return event
}

// RenterAccountSettledEvent is emitted when a renter account is fully settled and closed.
type RenterAccountSettledEvent struct {
	sharedDomain.BaseDomainEvent
	RenterID sharedDomain.ID `json:"renter_id"`
	LeaseID  sharedDomain.ID `json:"lease_id"`
}

func NewRenterAccountSettledEvent(accountID, tenantID, renterID, leaseID sharedDomain.ID) RenterAccountSettledEvent {
	event := RenterAccountSettledEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"account.renter.settled",
			accountID,
			"RenterAccount",
			sharedDomain.ID{},
			tenantID,
		),
		RenterID: renterID,
		LeaseID:  leaseID,
	}

	event.Payload["renter_id"] = renterID.String()
	event.Payload["lease_id"] = leaseID.String()

	return event
}

// RefundOverdueEvent is emitted when a renter's refund passes the 30-day deadline.
type RefundOverdueEvent struct {
	sharedDomain.BaseDomainEvent
	RenterID sharedDomain.ID    `json:"renter_id"`
	LeaseID  sharedDomain.ID    `json:"lease_id"`
	Balance  sharedDomain.Money `json:"balance"`
}

func NewRefundOverdueEvent(accountID, tenantID, renterID, leaseID sharedDomain.ID, balance sharedDomain.Money) RefundOverdueEvent {
	event := RefundOverdueEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"account.refund.overdue",
			accountID,
			"RenterAccount",
			sharedDomain.ID{},
			tenantID,
		),
		RenterID: renterID,
		LeaseID:  leaseID,
		Balance:  balance,
	}

	event.Payload["renter_id"] = renterID.String()
	event.Payload["lease_id"] = leaseID.String()
	event.Payload["balance"] = balance

	return event
}

// AccountSentToCollectionsEvent is emitted when a renter account is escalated to collections.
type AccountSentToCollectionsEvent struct {
	sharedDomain.BaseDomainEvent
	RenterID sharedDomain.ID    `json:"renter_id"`
	LeaseID  sharedDomain.ID    `json:"lease_id"`
	Balance  sharedDomain.Money `json:"balance"`
	Reason   string             `json:"reason"`
}

func NewAccountSentToCollectionsEvent(accountID, tenantID, renterID, leaseID sharedDomain.ID, balance sharedDomain.Money, reason string) AccountSentToCollectionsEvent {
	event := AccountSentToCollectionsEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"account.sent_to_collections",
			accountID,
			"RenterAccount",
			sharedDomain.ID{},
			tenantID,
		),
		RenterID: renterID,
		LeaseID:  leaseID,
		Balance:  balance,
		Reason:   reason,
	}

	event.Payload["renter_id"] = renterID.String()
	event.Payload["lease_id"] = leaseID.String()
	event.Payload["balance"] = balance
	event.Payload["reason"] = reason

	return event
}

// --- Owner Account Events ---

// OwnerAccountOpenedEvent is emitted when an owner account is created.
type OwnerAccountOpenedEvent struct {
	sharedDomain.BaseDomainEvent
	OwnerID sharedDomain.ID `json:"owner_id"`
}

func NewOwnerAccountOpenedEvent(accountID, tenantID, createdBy, ownerID sharedDomain.ID) OwnerAccountOpenedEvent {
	event := OwnerAccountOpenedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"account.owner.opened",
			accountID,
			"OwnerAccount",
			createdBy,
			tenantID,
		),
		OwnerID: ownerID,
	}

	event.Payload["owner_id"] = ownerID.String()

	return event
}

// OwnerAccountStatusChangedEvent is emitted when an owner account status changes.
type OwnerAccountStatusChangedEvent struct {
	sharedDomain.BaseDomainEvent
	FromStatus string `json:"from_status"`
	ToStatus   string `json:"to_status"`
	Reason     string `json:"reason"`
}

func NewOwnerAccountStatusChangedEvent(accountID, tenantID sharedDomain.ID, fromStatus, toStatus, reason string) OwnerAccountStatusChangedEvent {
	event := OwnerAccountStatusChangedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"account.owner.status_changed",
			accountID,
			"OwnerAccount",
			sharedDomain.ID{},
			tenantID,
		),
		FromStatus: fromStatus,
		ToStatus:   toStatus,
		Reason:     reason,
	}

	event.Payload["from_status"] = fromStatus
	event.Payload["to_status"] = toStatus
	event.Payload["reason"] = reason

	return event
}

// OwnerAccountReopenedEvent is emitted when a closed owner account is reopened
// to active by the legacy-import PostProcess reconciliation sweep (Bug E).
type OwnerAccountReopenedEvent struct {
	sharedDomain.BaseDomainEvent
	Reason string `json:"reason"`
}

func NewOwnerAccountReopenedEvent(accountID, tenantID sharedDomain.ID, reason string) OwnerAccountReopenedEvent {
	event := OwnerAccountReopenedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"account.owner.reopened",
			accountID,
			"OwnerAccount",
			sharedDomain.ID{},
			tenantID,
		),
		Reason: reason,
	}

	event.Payload["from_status"] = string(OwnerAccountStatusClosed)
	event.Payload["to_status"] = string(OwnerAccountStatusActive)
	event.Payload["reason"] = reason

	return event
}

// --- Agency Account Events ---

// AgencyAccountOpenedEvent is emitted when an agency account is created.
type AgencyAccountOpenedEvent struct {
	sharedDomain.BaseDomainEvent
}

func NewAgencyAccountOpenedEvent(accountID, tenantID, createdBy sharedDomain.ID) AgencyAccountOpenedEvent {
	event := AgencyAccountOpenedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"account.agency.opened",
			accountID,
			"AgencyAccount",
			createdBy,
			tenantID,
		),
	}

	return event
}

// AgencyAccountStatusChangedEvent is emitted when an agency account status changes.
type AgencyAccountStatusChangedEvent struct {
	sharedDomain.BaseDomainEvent
	FromStatus string `json:"from_status"`
	ToStatus   string `json:"to_status"`
	Reason     string `json:"reason"`
}

func NewAgencyAccountStatusChangedEvent(accountID, tenantID sharedDomain.ID, fromStatus, toStatus, reason string) AgencyAccountStatusChangedEvent {
	event := AgencyAccountStatusChangedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"account.agency.status_changed",
			accountID,
			"AgencyAccount",
			sharedDomain.ID{},
			tenantID,
		),
		FromStatus: fromStatus,
		ToStatus:   toStatus,
		Reason:     reason,
	}

	event.Payload["from_status"] = fromStatus
	event.Payload["to_status"] = toStatus
	event.Payload["reason"] = reason

	return event
}

// --- Ledger Events ---

// LedgerEntriesPostedEvent is emitted when entries are posted to the ledger.
type LedgerEntriesPostedEvent struct {
	sharedDomain.BaseDomainEvent
	TransactionID sharedDomain.ID `json:"transaction_id"`
	EntryCount    int             `json:"entry_count"`
	AccountIDs    []string        `json:"account_ids"`
}

func NewLedgerEntriesPostedEvent(transactionID, tenantID, postedBy sharedDomain.ID, entryCount int, accountIDs []string) LedgerEntriesPostedEvent {
	event := LedgerEntriesPostedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"ledger.entries.posted",
			transactionID,
			"LedgerEntry",
			postedBy,
			tenantID,
		),
		TransactionID: transactionID,
		EntryCount:    entryCount,
		AccountIDs:    accountIDs,
	}

	event.Payload["transaction_id"] = transactionID.String()
	event.Payload["entry_count"] = entryCount
	event.Payload["account_ids"] = accountIDs

	return event
}
