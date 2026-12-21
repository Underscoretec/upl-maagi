package domain

import (
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// RenterAccount tracks what a renter owes (or is owed) for a specific lease.
// One account per renter per lease. Opened when the lease activates, closed when
// the balance settles after termination.
type RenterAccount struct {
	sharedDomain.AggregateRoot

	// Renter identity
	RenterID   sharedDomain.ID `json:"renter_id"`
	RenterName string          `json:"renter_name,omitempty"`
	// RenterSalutation is the renter's title code, read from the renter on
	// load and never stored here. Empty for a company renter.
	RenterSalutation string `json:"renter_salutation,omitempty"`
	RenterEmail      string `json:"renter_email,omitempty"`
	RenterPhone      string `json:"renter_phone,omitempty"`

	// Lease context
	LeaseID      sharedDomain.ID  `json:"lease_id"`
	PropertyID   sharedDomain.ID  `json:"property_id"`
	UnitID       *sharedDomain.ID `json:"unit_id,omitempty"`
	OwnerID      sharedDomain.ID  `json:"owner_id"`
	EngagementID *sharedDomain.ID `json:"engagement_id,omitempty"`

	// Account status (renter-specific lifecycle)
	Status RenterAccountStatus `json:"status"`

	// BillingMode is a denormalized copy of rental.leases.billing_mode (IF-9 —
	// per-lease ledger-feeder exclusivity), set when the account is created so
	// the ledger feeders (InvoiceLedgerPoster, PaymentReceivedEventHandler, the
	// import matcher hook) can gate on it LOCALLY without a cross-module hop
	// back to rental.leases. "schedule" (default) = fed by the legacy
	// schedule-driven 4-leg projection; "invoice" = fed by the invoice
	// lifecycle (charge-on-issue + payment-on-allocation). Values must stay in
	// lockstep with rental/domain.BillingMode's string values. Added in
	// migration 20260808232733.
	BillingMode BillingMode `json:"billing_mode"`

	// Running balance (positive = renter owes agency, negative = agency owes renter)
	Balance  sharedDomain.Money `json:"balance"`
	Currency string             `json:"currency"`

	// Security deposit held by agency
	SecurityDepositHeld sharedDomain.Money `json:"security_deposit_held"`

	// Settlement context (populated after lease termination)
	SettlementDueDate   *time.Time       `json:"settlement_due_date,omitempty"`
	SettlementInvoiceID *sharedDomain.ID `json:"settlement_invoice_id,omitempty"`

	// Lifecycle
	OpenedAt time.Time  `json:"opened_at"`
	ClosedAt *time.Time `json:"closed_at,omitempty"`

	Notes    string               `json:"notes,omitempty"`
	Metadata sharedDomain.JSONRaw `json:"metadata"`
}

// RenterAccountStatus represents the status of a renter account.
type RenterAccountStatus string

const (
	RenterAccountStatusCurrent         RenterAccountStatus = "current"          // Active lease, balance zero or credit
	RenterAccountStatusInArrears       RenterAccountStatus = "in_arrears"       // Active lease, renter owes money
	RenterAccountStatusSettling        RenterAccountStatus = "settling"         // Lease terminated, settlement in progress
	RenterAccountStatusAwaitingPayment RenterAccountStatus = "awaiting_payment" // Settlement done, renter owes
	RenterAccountStatusAwaitingRefund  RenterAccountStatus = "awaiting_refund"  // Settlement done, agency owes refund
	RenterAccountStatusInCollections   RenterAccountStatus = "in_collections"   // Escalated to legal/collections
	RenterAccountStatusSettled         RenterAccountStatus = "settled"          // Zero balance, account closed
	RenterAccountStatusWrittenOff      RenterAccountStatus = "written_off"      // Debt forgiven
)

// validRenterAccountTransitions defines the allowed status transitions.
var validRenterAccountTransitions = map[RenterAccountStatus][]RenterAccountStatus{
	RenterAccountStatusCurrent: {
		RenterAccountStatusInArrears,
		RenterAccountStatusSettling,
		RenterAccountStatusSettled, // Zero balance, lease ended normally
	},
	RenterAccountStatusInArrears: {
		RenterAccountStatusCurrent,  // Renter caught up
		RenterAccountStatusSettling, // Lease terminated while in arrears
	},
	RenterAccountStatusSettling: {
		RenterAccountStatusAwaitingPayment,
		RenterAccountStatusAwaitingRefund,
		RenterAccountStatusSettled, // Zero balance after settlement
	},
	RenterAccountStatusAwaitingPayment: {
		RenterAccountStatusSettled,       // Renter paid
		RenterAccountStatusInCollections, // Escalated
		RenterAccountStatusWrittenOff,    // Debt forgiven
	},
	RenterAccountStatusAwaitingRefund: {
		RenterAccountStatusSettled, // Refund issued
	},
	RenterAccountStatusInCollections: {
		RenterAccountStatusSettled,    // Eventually paid
		RenterAccountStatusWrittenOff, // Debt forgiven
	},
	// settled and written_off are terminal states
}

// TableName returns the GORM table name.
func (RenterAccount) TableName() string {
	return "financial.renter_accounts"
}

// NewRenterAccount creates a new renter account when a lease activates.
func NewRenterAccount(
	renterID, leaseID, propertyID, ownerID, tenantID, createdBy sharedDomain.ID,
	unitID *sharedDomain.ID,
	securityDeposit sharedDomain.Money,
	currency string,
	renterName, renterEmail, renterPhone string,
) (*RenterAccount, error) {
	if renterID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invalid_renter_id", "Renter ID is required")
	}
	if leaseID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invalid_lease_id", "Lease ID is required")
	}
	if propertyID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invalid_property_id", "Property ID is required")
	}
	if ownerID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invalid_owner_id", "Owner ID is required")
	}
	if currency == "" {
		currency = "XOF"
	}

	now := time.Now().UTC()
	account := &RenterAccount{
		AggregateRoot:       sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		RenterID:            renterID,
		RenterName:          renterName,
		RenterEmail:         renterEmail,
		RenterPhone:         renterPhone,
		LeaseID:             leaseID,
		PropertyID:          propertyID,
		UnitID:              unitID,
		OwnerID:             ownerID,
		Status:              RenterAccountStatusCurrent,
		Balance:             sharedDomain.NewMoneyFromMinorUnits(0, currency),
		Currency:            currency,
		SecurityDepositHeld: securityDeposit,
		BillingMode:         BillingModeInvoice, // schedule mode is being retired; callers copy the lease mode
		OpenedAt:            now,
	}

	account.AddEvent(NewRenterAccountOpenedEvent(
		account.GetID(), tenantID, createdBy, renterID, leaseID, propertyID,
	))

	return account, nil
}

// GetID returns the account ID.
func (a *RenterAccount) GetID() sharedDomain.ID {
	return a.ID
}

// GetTenantID returns the tenant ID.
func (a *RenterAccount) GetTenantID() sharedDomain.ID {
	return a.TenantID
}

// UpdateBalance updates the running balance. Called after a ledger entry is posted.
func (a *RenterAccount) UpdateBalance(newBalance sharedDomain.Money) {
	a.Balance = newBalance
	a.IncrementVersion()
}

// UpdateStatus transitions the account to a new status.
func (a *RenterAccount) UpdateStatus(newStatus RenterAccountStatus, reason string) error {
	if !a.isValidTransition(newStatus) {
		return sharedDomain.NewDomainError(
			"invalid_status_transition",
			fmt.Sprintf("Cannot transition from %s to %s", a.Status, newStatus),
		)
	}

	oldStatus := a.Status
	a.Status = newStatus
	a.IncrementVersion()

	a.AddEvent(NewRenterAccountStatusChangedEvent(
		a.GetID(), a.GetTenantID(), string(oldStatus), string(newStatus), reason,
	))

	return nil
}

// InitiateSettlement moves the account into the settling phase.
func (a *RenterAccount) InitiateSettlement(dueDate time.Time) error {
	if err := a.UpdateStatus(RenterAccountStatusSettling, "Lease terminated, settlement initiated"); err != nil {
		return err
	}
	a.SettlementDueDate = &dueDate
	return nil
}

// CompleteSettlement transitions the account based on the final balance.
func (a *RenterAccount) CompleteSettlement() error {
	if a.Balance.IsZero() {
		return a.UpdateStatus(RenterAccountStatusSettled, "Settlement complete, zero balance")
	}
	if a.Balance.IsPositive() {
		return a.UpdateStatus(RenterAccountStatusAwaitingPayment, "Settlement complete, renter owes money")
	}
	// Negative balance = agency owes renter
	return a.UpdateStatus(RenterAccountStatusAwaitingRefund, "Settlement complete, refund due to renter")
}

// Close closes the account. Only valid if balance is zero.
func (a *RenterAccount) Close() error {
	if !a.Balance.IsZero() {
		return sharedDomain.NewDomainError(
			"cannot_close_with_balance",
			fmt.Sprintf("Cannot close account with balance %s", a.Balance.String()),
		)
	}

	now := time.Now().UTC()
	a.ClosedAt = &now

	if a.Status != RenterAccountStatusSettled && a.Status != RenterAccountStatusWrittenOff {
		if err := a.UpdateStatus(RenterAccountStatusSettled, "Account closed, zero balance"); err != nil {
			return err
		}
	}

	a.AddEvent(NewRenterAccountSettledEvent(a.GetID(), a.GetTenantID(), a.RenterID, a.LeaseID))

	return nil
}

// WriteOff forgives the outstanding balance.
func (a *RenterAccount) WriteOff(approvedBy sharedDomain.ID, reason string) error {
	if a.Balance.IsZero() {
		return sharedDomain.NewDomainError("no_balance_to_write_off", "Account has zero balance")
	}

	if err := a.UpdateStatus(RenterAccountStatusWrittenOff, reason); err != nil {
		return err
	}

	now := time.Now().UTC()
	a.ClosedAt = &now
	a.IncrementVersion()

	return nil
}

// EscalateToCollections marks the account for legal/collections escalation.
func (a *RenterAccount) EscalateToCollections(reason string) error {
	return a.UpdateStatus(RenterAccountStatusInCollections, reason)
}

// IsOverdueRefund returns true if the account has an overdue refund.
func (a *RenterAccount) IsOverdueRefund() bool {
	if a.Status != RenterAccountStatusAwaitingRefund {
		return false
	}
	if a.SettlementDueDate == nil {
		return false
	}
	return time.Now().UTC().After(*a.SettlementDueDate)
}

// IsClosed returns true if the account has been closed.
func (a *RenterAccount) IsClosed() bool {
	return a.ClosedAt != nil
}

// CheckArrearsStatus evaluates the balance and updates status if needed.
// Call after posting charge or payment entries during an active lease.
func (a *RenterAccount) CheckArrearsStatus() error {
	if a.Status != RenterAccountStatusCurrent && a.Status != RenterAccountStatusInArrears {
		return nil // Don't change status during settlement or after closure
	}

	if a.Balance.IsPositive() && a.Status == RenterAccountStatusCurrent {
		return a.UpdateStatus(RenterAccountStatusInArrears, "Outstanding balance detected")
	}
	if !a.Balance.IsPositive() && a.Status == RenterAccountStatusInArrears {
		return a.UpdateStatus(RenterAccountStatusCurrent, "Balance cleared")
	}
	return nil
}

// isValidTransition checks if a status transition is allowed.
func (a *RenterAccount) isValidTransition(newStatus RenterAccountStatus) bool {
	allowed, exists := validRenterAccountTransitions[a.Status]
	if !exists {
		return false // Terminal state
	}
	for _, s := range allowed {
		if s == newStatus {
			return true
		}
	}
	return false
}
