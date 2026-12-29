package domain

import (
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// AdvanceKind says what an owner advance is. Loans (repaid from a sale or on a
// schedule) are a later increment; today every record is an advance.
type AdvanceKind string

const (
	AdvanceKindAdvance AdvanceKind = "advance"
	AdvanceKindLoan    AdvanceKind = "loan"
)

// AdvanceFundingSource says whose cash an advance was paid from.
type AdvanceFundingSource string

const (
	// FundingAgencyFunds: paid from the agency's own money. Trust cash is
	// untouched; what the owner owes is the agency's receivable.
	FundingAgencyFunds AdvanceFundingSource = "agency_funds"
	// FundingTrust: paid from trust cash, where the agency allows it.
	FundingTrust AdvanceFundingSource = "trust"
)

// IsValid reports whether f is a known funding source.
func (f AdvanceFundingSource) IsValid() bool {
	return f == FundingAgencyFunds || f == FundingTrust
}

// AdvanceTerms are the register terms set when an advance is requested.
type AdvanceTerms struct {
	FundingSource AdvanceFundingSource
	RecoveryStart *time.Time
	AgreementNote string
}

// SetTerms applies register terms to a requested advance. An empty funding
// source keeps the current one; the recovery start is normalised to the first
// day of its month.
func (a *OwnerAdvance) SetTerms(t AdvanceTerms) error {
	if a.Status != AdvanceRequested {
		return sharedDomain.NewDomainError("advance_terms_locked", "terms can only change while the advance is requested")
	}
	if t.FundingSource != "" {
		if !t.FundingSource.IsValid() {
			return sharedDomain.NewDomainError("invalid_funding_source", "funding source must be agency_funds or trust")
		}
		a.FundingSource = t.FundingSource
	}
	if t.RecoveryStart != nil {
		m := time.Date(t.RecoveryStart.Year(), t.RecoveryStart.Month(), 1, 0, 0, 0, 0, time.UTC)
		a.RecoveryStart = &m
	} else {
		a.RecoveryStart = nil
	}
	a.AgreementNote = strings.TrimSpace(t.AgreementNote)
	return nil
}

// AdvancePolicy is the agency's advance policy. Until the settings screen
// exists, DefaultAdvancePolicy is what every agency gets.
type AdvancePolicy struct {
	// DefaultFundingSource is used when a request names none.
	DefaultFundingSource AdvanceFundingSource
	// TrustFundingAllowed lets advances be paid from trust cash; client-money
	// rules restrict this in some places, so it is off unless the agency turns it on.
	TrustFundingAllowed bool
	// TrustFundingCap, when positive, caps the total outstanding advances
	// funded from trust (minor units of the agency currency).
	TrustFundingCap int64
	// ApprovalThreshold: advances above it (minor units) need someone holding
	// financial:advance_approve (the agency owner). Zero means every advance needs
	// it, which is the default. It applies alike to advances requested on their
	// own and to the advance part of a payout or batch.
	ApprovalThreshold int64
}

// DefaultAdvancePolicy is the platform default.
func DefaultAdvancePolicy() AdvancePolicy {
	return AdvancePolicy{
		DefaultFundingSource: FundingAgencyFunds,
		TrustFundingAllowed:  false,
		ApprovalThreshold:    0, // every advance needs the agency owner
	}
}

// NeedsApprover reports whether approving this advance needs the
// advance-approval permission under the policy.
func (p AdvancePolicy) NeedsApprover(principal sharedDomain.Money) bool {
	return p.ApprovalThreshold <= 0 || principal.Amount > p.ApprovalThreshold
}

// FundsCheck is the result of checking an owner's reserve before advancing:
// what they asked for, what their cleared funds already cover, and the
// shortfall that would be advanced.
type FundsCheck struct {
	Requested   sharedDomain.Money `json:"requested"`
	Reserve     sharedDomain.Money `json:"reserve"`
	FromReserve sharedDomain.Money `json:"from_reserve"`
	ToAdvance   sharedDomain.Money `json:"to_advance"`
}

// NewFundsCheck splits a request between the owner's reserve and an advance.
// A negative reserve counts as zero.
func NewFundsCheck(requested, reserve sharedDomain.Money) FundsCheck {
	avail := reserve.Amount
	if avail < 0 {
		avail = 0
	}
	from := requested.Amount
	if avail < from {
		from = avail
	}
	cur := requested.Currency
	return FundsCheck{
		Requested:   requested,
		Reserve:     sharedDomain.NewMoneyFromMinorUnits(reserve.Amount, cur),
		FromReserve: sharedDomain.NewMoneyFromMinorUnits(from, cur),
		ToAdvance:   sharedDomain.NewMoneyFromMinorUnits(requested.Amount-from, cur),
	}
}

// NewCostAdvance records an advance for an owner cost the agency paid when the
// owner's funds could not cover it (an expense with funded_by = agency_advance).
// The cost's own ledger posting already charged the owner's balance, so the
// advance is carried there: it is created disbursed and at once settled
// ("carried on the owner balance"), posts nothing, and is never recovered from
// rent separately — rent refills the owner's balance as it does for any cost.
// Recovering it again would charge the owner twice. Cash advances, by
// contrast, are held apart from the owner balance and recovered explicitly.
func NewCostAdvance(
	ownerID sharedDomain.ID,
	propertyID *sharedDomain.ID,
	amount sharedDomain.Money,
	expenseID sharedDomain.ID,
	description string,
	costTransactionID sharedDomain.ID,
	tenantID, actorID sharedDomain.ID,
) (*OwnerAdvance, error) {
	reason := "Owner cost paid by the agency: " + strings.TrimSpace(description)
	a, err := NewOwnerAdvance(ownerID, propertyID, amount, nil, RecoupmentFull, nil, nil,
		reason, "", nil, tenantID, actorID)
	if err != nil {
		return nil, err
	}
	// The cost was paid through the ordinary expense posting (trust cash).
	a.FundingSource = FundingTrust
	a.Metadata["expense_id"] = expenseID.String()
	a.Metadata["source"] = "owner_cost"
	if err := a.Approve(actorID); err != nil {
		return nil, err
	}
	if err := a.Disburse(costTransactionID, time.Now().UTC()); err != nil {
		return nil, err
	}
	if _, err := a.ApplyRecoupment(a.OutstandingAmount); err != nil {
		return nil, err
	}
	a.Metadata["carried_on_owner_balance"] = true
	return a, nil
}

// DisburseFromAgencyFunds marks an approved advance paid out of the agency's
// own money. Trust cash does not move, so there is no ledger transaction: the
// owner's balance is untouched until rent recovers the advance, and that
// recovery is what posts.
func (a *OwnerAdvance) DisburseFromAgencyFunds(disbursedAt time.Time) error {
	if a.Status != AdvanceApproved {
		return sharedDomain.NewDomainError("invalid_transition", "cannot disburse an advance that is not approved")
	}
	a.Status = AdvanceDisbursed
	a.DisbursedAt = &disbursedAt
	a.OutstandingAmount = a.PrincipalAmount
	a.IncrementVersion()
	a.AddEvent(NewOwnerAdvanceDisbursedEvent(a, a.ID))
	return nil
}

// RecoveryDueOn reports whether rent collected at t may recover this advance:
// it must be open, and t must fall in or after the agreed start month.
func (a *OwnerAdvance) RecoveryDueOn(t time.Time) bool {
	if !a.IsOpen() || a.OutstandingAmount.Amount <= 0 {
		return false
	}
	if a.RecoveryStart == nil {
		return true
	}
	u := t.UTC()
	month := time.Date(u.Year(), u.Month(), 1, 0, 0, 0, 0, time.UTC)
	return !month.Before(*a.RecoveryStart)
}

// AdvanceSourceTaxPayment marks an advance for a shortfall of a payment to the tax authority (property tax redesign
// P0.4c): requested with the draft payment, approved like any advance, paid when the payment is sent (approving it
// pays nothing by itself), withdrawn if the payment is cancelled. Metadata "source" holds it, "disbursement_id"
// the payment.
const AdvanceSourceTaxPayment = "tax_payment"

// PaidWithTaxPayment reports whether the advance is paid by a payment to the tax authority when it is sent.
func (a *OwnerAdvance) PaidWithTaxPayment() bool {
	if a == nil || a.Metadata == nil {
		return false
	}
	src, _ := a.Metadata["source"].(string)
	return src == AdvanceSourceTaxPayment
}

// Withdraw ends an advance that was requested or approved but never paid, because what it was for will not happen
// (the payment it funds was cancelled). It ends as rejected, with the reason.
func (a *OwnerAdvance) Withdraw(by sharedDomain.ID, reason string) error {
	if a.Status != AdvanceRequested && a.Status != AdvanceApproved {
		return sharedDomain.NewDomainError("invalid_transition", "only an advance not paid yet can be withdrawn")
	}
	a.Status = AdvanceRejected
	a.IncrementVersion()
	a.AddEvent(NewOwnerAdvanceRejectedEvent(a, by, reason))
	return nil
}
