package domain

import (
	"fmt"

	sharedDomain "maagi/internal/shared/domain"
)

// VendorAccountStatus represents the operational status of a VendorAccount.
type VendorAccountStatus string

const (
	VendorAccountStatusActive    VendorAccountStatus = "active"
	VendorAccountStatusSuspended VendorAccountStatus = "suspended"
	VendorAccountStatusClosed    VendorAccountStatus = "closed"
)

var validVendorAccountStatuses = map[VendorAccountStatus]struct{}{
	VendorAccountStatusActive:    {},
	VendorAccountStatusSuspended: {},
	VendorAccountStatusClosed:    {},
}

// IsValid returns true if s is a known VendorAccountStatus value.
func (s VendorAccountStatus) IsValid() bool {
	_, ok := validVendorAccountStatuses[s]
	return ok
}

var validVendorAccountTransitions = map[VendorAccountStatus][]VendorAccountStatus{
	VendorAccountStatusActive: {
		VendorAccountStatusSuspended,
		VendorAccountStatusClosed,
	},
	VendorAccountStatusSuspended: {
		VendorAccountStatusActive,
		VendorAccountStatusClosed,
	},
	// closed is terminal
}

// VendorAccount tracks what the agency owes a vendor (accounts-payable balance).
//
// Balance semantics: positive = agency owes vendor; negative = vendor owes agency
// (rare, e.g. advance payment or credit note).
//
// A new approved expense credits the vendor account (balance increases).
// Marking an expense paid debits the vendor account (balance decreases).
//
// One VendorAccount exists per Vendor per tenant. Table: financial.vendor_accounts.
type VendorAccount struct {
	sharedDomain.AggregateRoot

	// VendorID is the FK to financial.vendors (1:1 per tenant).
	VendorID sharedDomain.ID `json:"vendor_id"`

	// Balance in minor units, stored as JSONB.
	Balance sharedDomain.Money `json:"balance"`

	// Currency is locked at account creation; all Credit/Debit operations must
	// use the same currency.
	Currency string `json:"currency"`

	Status VendorAccountStatus `json:"status"`
}

// TableName returns the GORM table name.
func (VendorAccount) TableName() string {
	return "financial.vendor_accounts"
}

// NewVendorAccount creates a VendorAccount with a zero balance for the given vendor.
func NewVendorAccount(
	tenantID sharedDomain.ID,
	vendorID sharedDomain.ID,
	currency string,
	createdBy sharedDomain.ID,
) (*VendorAccount, error) {
	if vendorID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invalid_vendor_id", "vendor ID is required")
	}
	if currency == "" {
		return nil, sharedDomain.NewDomainError("invalid_currency", "currency is required")
	}

	account := &VendorAccount{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		VendorID:      vendorID,
		Balance:       sharedDomain.NewMoneyFromMinorUnits(0, currency),
		Currency:      currency,
		Status:        VendorAccountStatusActive,
	}

	return account, nil
}

// Credit increases the vendor account balance (agency owes vendor more).
// This is called when an expense is approved. Requires active status and matching currency.
func (a *VendorAccount) Credit(amount sharedDomain.Money) error {
	if err := a.requireActive(); err != nil {
		return err
	}
	if err := a.requireCurrencyMatch(amount); err != nil {
		return err
	}
	if !amount.IsPositive() {
		return sharedDomain.NewDomainError("invalid_amount", "credit amount must be positive")
	}

	newBalance, err := a.Balance.Add(amount)
	if err != nil {
		return sharedDomain.NewDomainError("balance_update_failed", err.Error())
	}
	a.Balance = newBalance
	a.IncrementVersion()
	return nil
}

// Debit decreases the vendor account balance (vendor has been paid).
// This is called when an expense is marked paid. Returns a domain error if it
// would cause the balance to go negative (overpayment guard).
// Requires active status and matching currency.
func (a *VendorAccount) Debit(amount sharedDomain.Money) error {
	if err := a.requireActive(); err != nil {
		return err
	}
	if err := a.requireCurrencyMatch(amount); err != nil {
		return err
	}
	if !amount.IsPositive() {
		return sharedDomain.NewDomainError("invalid_amount", "debit amount must be positive")
	}

	newBalance, err := a.Balance.Subtract(amount)
	if err != nil {
		return sharedDomain.NewDomainError("balance_update_failed", err.Error())
	}
	if newBalance.IsNegative() {
		return sharedDomain.NewDomainError(
			"insufficient_balance",
			fmt.Sprintf("debit of %s would exceed vendor account balance of %s", amount.String(), a.Balance.String()),
		)
	}
	a.Balance = newBalance
	a.IncrementVersion()
	return nil
}

// Suspend transitions the account from active to suspended.
func (a *VendorAccount) Suspend() error {
	return a.transitionStatus(VendorAccountStatusSuspended)
}

// Reactivate transitions the account from suspended to active.
func (a *VendorAccount) Reactivate() error {
	return a.transitionStatus(VendorAccountStatusActive)
}

// Close permanently closes the account. Terminal state.
func (a *VendorAccount) Close() error {
	return a.transitionStatus(VendorAccountStatusClosed)
}

// transitionStatus executes a status transition with validation.
func (a *VendorAccount) transitionStatus(target VendorAccountStatus) error {
	allowed, exists := validVendorAccountTransitions[a.Status]
	if !exists {
		return sharedDomain.NewDomainError(
			"invalid_status_transition",
			fmt.Sprintf("cannot transition vendor account from %s to %s", a.Status, target),
		)
	}
	valid := false
	for _, s := range allowed {
		if s == target {
			valid = true
			break
		}
	}
	if !valid {
		return sharedDomain.NewDomainError(
			"invalid_status_transition",
			fmt.Sprintf("cannot transition vendor account from %s to %s", a.Status, target),
		)
	}
	a.Status = target
	a.IncrementVersion()
	return nil
}

// requireActive returns a domain error if the account is not active.
func (a *VendorAccount) requireActive() error {
	if a.Status != VendorAccountStatusActive {
		return sharedDomain.NewDomainError(
			"account_not_active",
			fmt.Sprintf("vendor account is %s; only active accounts accept transactions", a.Status),
		)
	}
	return nil
}

// requireCurrencyMatch returns a domain error if amount currency differs from
// the account currency.
func (a *VendorAccount) requireCurrencyMatch(amount sharedDomain.Money) error {
	if amount.Currency != a.Currency {
		return sharedDomain.NewDomainError(
			"currency_mismatch",
			fmt.Sprintf("amount currency %s does not match account currency %s", amount.Currency, a.Currency),
		)
	}
	return nil
}
