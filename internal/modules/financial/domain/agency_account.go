package domain

import (
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// AgencyAccountKind identifies the purpose of an agency account row.
// Each tenant has exactly one row per kind (enforced by UNIQUE(tenant_id, kind)).
type AgencyAccountKind string

const (
	// AgencyAccountKindCommissionRevenue is the primary account that accumulates
	// commission income credited when rent payments are posted via double-entry.
	// All pre-P5 rows are backfilled to this kind by the migration.
	AgencyAccountKindCommissionRevenue AgencyAccountKind = "commission_revenue"

	// AgencyAccountKindCash represents the agency's liquid cash position.
	// It is debited whenever the agency pays out an owner, recording the
	// cash outflow as the second leg of the payout double-entry.
	AgencyAccountKindCash AgencyAccountKind = "cash"

	// AgencyAccountKindDepositLiability tracks refundable security deposits the
	// agency holds on behalf of renters (agency-held custody only). It is a
	// trust liability — credited when a deposit is collected into trust, debited
	// on refund or forfeit — kept separate from both commission revenue and the
	// agency's own cash so the trust balance-sheet identity holds (Model B 2a).
	AgencyAccountKindDepositLiability AgencyAccountKind = "deposit_liability"
)

// Validate returns an error when the kind is not one of the recognised values.
func (k AgencyAccountKind) Validate() error {
	switch k {
	case AgencyAccountKindCommissionRevenue, AgencyAccountKindCash, AgencyAccountKindDepositLiability:
		return nil
	default:
		return sharedDomain.NewDomainError(
			"invalid_agency_account_kind",
			fmt.Sprintf("unknown agency account kind %q; valid values: commission_revenue, cash, deposit_liability", string(k)),
		)
	}
}

// AgencyAccount tracks the agency's own financial position within a tenant.
// Each tenant now has two rows — one per AgencyAccountKind — enforced by
// the UNIQUE(tenant_id, kind) database constraint added in migration
// 20260517000001_add_agency_account_kind.sql.
// Positive balance = net income/assets; negative = net loss/liabilities.
type AgencyAccount struct {
	sharedDomain.AggregateRoot

	// Account identity
	Name   string              `json:"name"`
	Status AgencyAccountStatus `json:"status"`

	// Kind distinguishes the commission-revenue account from the cash account.
	// Default 'commission_revenue' matches the database column default so that
	// existing GORM create operations (GetOrCreate) continue to produce the
	// commission_revenue row without explicit assignment.
	Kind AgencyAccountKind `json:"kind"`

	// Running balance.
	//
	// Balance is the legacy single scalar (the kind-row's balance). M2 adds
	// Balances — the bucketed breakdown of the tenant's single agency account
	// (cash / commission / deposit_liability / other). During the migration both
	// are populated; once the per-kind rows are collapsed, Balances is the source
	// of truth and Balance is retired.
	Balance  sharedDomain.Money `json:"balance"`
	Balances AgencyBalances     `json:"balances"`
	Currency string             `json:"currency"`

	// Fiscal year configuration
	FiscalYearStart int `json:"fiscal_year_start"`

	// Lifecycle
	OpenedAt time.Time  `json:"opened_at"`
	ClosedAt *time.Time `json:"closed_at,omitempty"`

	Notes    string               `json:"notes,omitempty"`
	Metadata sharedDomain.JSONRaw `json:"metadata"`
}

// AgencyAccountStatus represents the status of an agency account.
type AgencyAccountStatus string

const (
	AgencyAccountStatusActive    AgencyAccountStatus = "active"
	AgencyAccountStatusSuspended AgencyAccountStatus = "suspended"
	AgencyAccountStatusClosed    AgencyAccountStatus = "closed"
)

// validAgencyAccountTransitions defines the allowed status transitions.
var validAgencyAccountTransitions = map[AgencyAccountStatus][]AgencyAccountStatus{
	AgencyAccountStatusActive: {
		AgencyAccountStatusSuspended,
		AgencyAccountStatusClosed,
	},
	AgencyAccountStatusSuspended: {
		AgencyAccountStatusActive,
		AgencyAccountStatusClosed,
	},
	// closed is terminal
}

// TableName returns the GORM table name.
func (AgencyAccount) TableName() string {
	return "financial.agency_accounts"
}

// NewAgencyAccount creates a new commission_revenue agency account for a tenant.
// This is the primary constructor; the resulting account has kind =
// AgencyAccountKindCommissionRevenue so that all call-sites that do not yet
// know about the kind field continue to work without modification.
func NewAgencyAccount(tenantID, createdBy sharedDomain.ID, currency string) (*AgencyAccount, error) {
	return newAgencyAccountWithKind(tenantID, createdBy, currency, AgencyAccountKindCommissionRevenue)
}

// NewCashAgencyAccount creates a new cash-kind agency account for a tenant.
// Used by the tenant-provisioning path (P5 task 5.4) and the Goose migration
// backfill; the cash account is the debit leg of every owner payout.
func NewCashAgencyAccount(tenantID, createdBy sharedDomain.ID, currency string) (*AgencyAccount, error) {
	return newAgencyAccountWithKind(tenantID, createdBy, currency, AgencyAccountKindCash)
}

// NewDepositLiabilityAgencyAccount creates a new deposit_liability-kind agency
// account for a tenant — the trust account that holds agency-held renter
// security deposits (Model B 2a).
func NewDepositLiabilityAgencyAccount(tenantID, createdBy sharedDomain.ID, currency string) (*AgencyAccount, error) {
	return newAgencyAccountWithKind(tenantID, createdBy, currency, AgencyAccountKindDepositLiability)
}

// newAgencyAccountWithKind is the internal constructor shared by both public
// factories above. It validates inputs, sets a zero balance, and appends the
// AccountOpened domain event.
func newAgencyAccountWithKind(tenantID, createdBy sharedDomain.ID, currency string, kind AgencyAccountKind) (*AgencyAccount, error) {
	if tenantID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invalid_tenant_id", "Tenant ID is required")
	}
	if err := kind.Validate(); err != nil {
		return nil, err
	}
	if currency == "" {
		currency = "XOF"
	}

	name := "Agency Account"
	switch kind {
	case AgencyAccountKindCash:
		name = "Agency Cash Account"
	case AgencyAccountKindDepositLiability:
		name = "Agency Deposit Liability Account"
	}

	now := time.Now().UTC()
	account := &AgencyAccount{
		AggregateRoot:   sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		Name:            name,
		Kind:            kind,
		Status:          AgencyAccountStatusActive,
		Balance:         sharedDomain.NewMoneyFromMinorUnits(0, currency),
		Currency:        currency,
		FiscalYearStart: 1,
		OpenedAt:        now,
	}

	account.AddEvent(NewAgencyAccountOpenedEvent(
		account.GetID(), tenantID, createdBy,
	))

	return account, nil
}

// GetID returns the account ID.
func (a *AgencyAccount) GetID() sharedDomain.ID {
	return a.ID
}

// GetTenantID returns the tenant ID.
func (a *AgencyAccount) GetTenantID() sharedDomain.ID {
	return a.TenantID
}

// UpdateBalance updates the running balance.
func (a *AgencyAccount) UpdateBalance(newBalance sharedDomain.Money) {
	a.Balance = newBalance
	a.IncrementVersion()
}

// UpdateStatus transitions the account to a new status.
func (a *AgencyAccount) UpdateStatus(newStatus AgencyAccountStatus, reason string) error {
	if !a.isValidTransition(newStatus) {
		return sharedDomain.NewDomainError(
			"invalid_status_transition",
			fmt.Sprintf("Cannot transition from %s to %s", a.Status, newStatus),
		)
	}

	oldStatus := a.Status
	a.Status = newStatus
	a.IncrementVersion()

	a.AddEvent(NewAgencyAccountStatusChangedEvent(
		a.GetID(), a.GetTenantID(), string(oldStatus), string(newStatus), reason,
	))

	return nil
}

// IsClosed returns true if the account has been closed.
func (a *AgencyAccount) IsClosed() bool {
	return a.ClosedAt != nil
}

// isValidTransition checks if a status transition is allowed.
func (a *AgencyAccount) isValidTransition(newStatus AgencyAccountStatus) bool {
	allowed, exists := validAgencyAccountTransitions[a.Status]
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
