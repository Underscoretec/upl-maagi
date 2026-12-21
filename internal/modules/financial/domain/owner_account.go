package domain

import (
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// OwnerAccount tracks what the agency owes an owner.
// One account per owner (spans all their properties). Opened when the owner is
// onboarded, rarely closed.
type OwnerAccount struct {
	sharedDomain.AggregateRoot

	// Owner identity
	OwnerID   sharedDomain.ID `json:"owner_id"`
	OwnerName string          `json:"owner_name,omitempty"`
	// OwnerSalutation is the owner's title code, read from the owner on
	// load and never stored here. Empty for a company owner.
	OwnerSalutation string `json:"owner_salutation,omitempty"`
	OwnerEmail      string `json:"owner_email,omitempty"`
	OwnerPhone      string `json:"owner_phone,omitempty"`

	// Account status — LEGACY conflated field (lifecycle + accounting). Being
	// superseded by the two-axis model (account_state + projected lifecycle);
	// kept for back-compat until all readers migrate. See AccountState below and
	// docs/proposals/agency/ledger/account-status-model-and-owner-lifecycle.md.
	Status OwnerAccountStatus `json:"status"`

	// AccountState is the ACCOUNTING axis of the two-axis status model (Model B).
	// The relationship LIFECYCLE (draft/active/dormant/inactive) is NOT stored
	// here — it is projected from the owner's engagement portfolio (see
	// OwnerLifecycle / ProjectOwnerLifecycle).
	AccountState OwnerAccountState `json:"account_state"`

	// Running balance (positive = agency owes owner, negative = owner owes agency)
	Balance  sharedDomain.Money `json:"balance"`
	Currency string             `json:"currency"`

	// Commission configuration (denormalized from owner for fast access)
	CommissionType string  `json:"commission_type,omitempty"` // percentage, fixed, tiered
	CommissionRate float64 `json:"commission_rate"`

	// Payment schedule
	PaymentScheduleID    *sharedDomain.ID `json:"payment_schedule_id,omitempty"`
	PrimaryBankAccountID *sharedDomain.ID `json:"primary_bank_account_id,omitempty"`
	TaxManagement        string           `json:"tax_management,omitempty"` // owner, agency, exempt

	// Last payout tracking
	LastStatementID *sharedDomain.ID `json:"last_statement_id,omitempty"`
	LastPayoutDate  *time.Time       `json:"last_payout_date,omitempty"`

	// Lifecycle
	OpenedAt time.Time  `json:"opened_at"`
	ClosedAt *time.Time `json:"closed_at,omitempty"`

	Notes    string               `json:"notes,omitempty"`
	Metadata sharedDomain.JSONRaw `json:"metadata"`
}

// OwnerAccountStatus represents the status of an owner account.
type OwnerAccountStatus string

const (
	OwnerAccountStatusActive           OwnerAccountStatus = "active"            // Normal state
	OwnerAccountStatusPendingPayout    OwnerAccountStatus = "pending_payout"    // Balance accumulated, awaiting payment wave
	OwnerAccountStatusPayoutProcessing OwnerAccountStatus = "payout_processing" // Payment wave in progress
	OwnerAccountStatusOverpaid         OwnerAccountStatus = "overpaid"          // Owner was paid more than earned
	OwnerAccountStatusSuspended        OwnerAccountStatus = "suspended"         // Temporarily frozen
	OwnerAccountStatusClosed           OwnerAccountStatus = "closed"            // Relationship ended
)

// validOwnerAccountTransitions defines the allowed status transitions.
var validOwnerAccountTransitions = map[OwnerAccountStatus][]OwnerAccountStatus{
	OwnerAccountStatusActive: {
		OwnerAccountStatusPendingPayout,
		OwnerAccountStatusOverpaid, // Engagement closed while balance is negative
		OwnerAccountStatusSuspended,
		OwnerAccountStatusClosed,
	},
	OwnerAccountStatusPendingPayout: {
		OwnerAccountStatusPayoutProcessing,
		OwnerAccountStatusActive, // Balance cleared without payout (adjustment)
		OwnerAccountStatusSuspended,
	},
	OwnerAccountStatusPayoutProcessing: {
		OwnerAccountStatusActive,   // Payout completed
		OwnerAccountStatusOverpaid, // Payout exceeded balance
	},
	OwnerAccountStatusOverpaid: {
		OwnerAccountStatusActive, // Next collection covers the overpayment
	},
	OwnerAccountStatusSuspended: {
		OwnerAccountStatusActive, // Reinstated
		OwnerAccountStatusClosed,
	},
	// closed → active is permitted only via the dedicated Reopen method,
	// which is used exclusively by the legacy-import PostProcess reconciliation
	// sweep (Bug E). The general UpdateStatus path still rejects this transition
	// because validOwnerAccountTransitions is not consulted by Reopen.
}

// TableName returns the GORM table name.
func (OwnerAccount) TableName() string {
	return "financial.owner_accounts"
}

// NewOwnerAccount creates a new owner account when an owner is onboarded.
func NewOwnerAccount(
	ownerID, tenantID, createdBy sharedDomain.ID,
	currency string,
	commissionType string,
	commissionRate float64,
	ownerName, ownerEmail, ownerPhone string,
) (*OwnerAccount, error) {
	if ownerID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invalid_owner_id", "Owner ID is required")
	}
	if currency == "" {
		currency = "XOF"
	}

	now := time.Now().UTC()
	account := &OwnerAccount{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		OwnerID:        ownerID,
		OwnerName:      ownerName,
		OwnerEmail:     ownerEmail,
		OwnerPhone:     ownerPhone,
		Status:         OwnerAccountStatusActive,
		Balance:        sharedDomain.NewMoneyFromMinorUnits(0, currency),
		Currency:       currency,
		CommissionType: commissionType,
		CommissionRate: commissionRate,
		TaxManagement:  "owner",
		OpenedAt:       now,
	}

	account.AddEvent(NewOwnerAccountOpenedEvent(
		account.GetID(), tenantID, createdBy, ownerID,
	))

	return account, nil
}

// GetID returns the account ID.
func (a *OwnerAccount) GetID() sharedDomain.ID {
	return a.ID
}

// GetTenantID returns the tenant ID.
func (a *OwnerAccount) GetTenantID() sharedDomain.ID {
	return a.TenantID
}

// UpdateBalance updates the running balance.
func (a *OwnerAccount) UpdateBalance(newBalance sharedDomain.Money) {
	a.Balance = newBalance
	a.IncrementVersion()
}

// UpdateStatus transitions the account to a new status.
func (a *OwnerAccount) UpdateStatus(newStatus OwnerAccountStatus, reason string) error {
	if !a.isValidTransition(newStatus) {
		return sharedDomain.NewDomainError(
			"invalid_status_transition",
			fmt.Sprintf("Cannot transition from %s to %s", a.Status, newStatus),
		)
	}

	oldStatus := a.Status
	a.Status = newStatus
	a.IncrementVersion()

	a.AddEvent(NewOwnerAccountStatusChangedEvent(
		a.GetID(), a.GetTenantID(), string(oldStatus), string(newStatus), reason,
	))

	return nil
}

// Reopen transitions a closed account back to active. This is a dedicated path
// for the legacy-import PostProcess reconciliation sweep (Bug E): when row
// ordering causes an account to be created as "closed" because the first row's
// engagement is terminated, but later rows reveal active engagements for the
// same owner. Only closed → active is permitted; all other source states return
// an error.
func (a *OwnerAccount) Reopen(reason string) error {
	if a.Status != OwnerAccountStatusClosed {
		return sharedDomain.NewDomainError(
			"reopen_requires_closed",
			fmt.Sprintf("Reopen requires account in 'closed' state, got '%s'", a.Status),
		)
	}

	a.Status = OwnerAccountStatusActive
	a.IncrementVersion()

	a.AddEvent(NewOwnerAccountReopenedEvent(
		a.GetID(), a.GetTenantID(), reason,
	))

	return nil
}

// RecordPayout updates the last payout date after a successful payout.
func (a *OwnerAccount) RecordPayout(payoutDate time.Time, statementID *sharedDomain.ID) {
	a.LastPayoutDate = &payoutDate
	if statementID != nil {
		a.LastStatementID = statementID
	}
	a.IncrementVersion()
}

// IsClosed returns true if the account has been closed.
func (a *OwnerAccount) IsClosed() bool {
	return a.ClosedAt != nil
}

// isValidTransition checks if a status transition is allowed.
func (a *OwnerAccount) isValidTransition(newStatus OwnerAccountStatus) bool {
	allowed, exists := validOwnerAccountTransitions[a.Status]
	if !exists {
		return false
	}
	for _, s := range allowed {
		if s == newStatus {
			return true
		}
	}
	return false
}
