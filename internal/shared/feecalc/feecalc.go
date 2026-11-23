// Package feecalc is the pure fee-calculation engine. Given a resolved fee's
// calculation kind and inputs, it returns the per-unit line amount in minor
// units — no I/O, no rounding surprises (integer minor-unit math; XOF exp 0 =>
// no ×100). Quantity is applied by the caller (a line may bill N units); this
// returns the unit price. The kind set grows as the customization rules land
// (05-fee-calculation-engine.md; 07-go-forward-generation.md §1.3 decision #10).
package feecalc

import (
	"fmt"

	sharedDomain "maagi/internal/shared/domain"
)

// Kind is a fee calculation kind. Values match domain.CalcKind so the two are
// string-compatible across the module boundary.
type Kind string

const (
	KindFixed Kind = "fixed"
	// KindPercentOfMonthlyRent is the original percent kind. Equivalent to
	// KindPercentOfBase with Base=monthly_rent; kept for the already-shipped
	// agency_fee path and back-compat.
	KindPercentOfMonthlyRent Kind = "percent_of_monthly_rent"
	// KindPercentOfBase is percent (RateBP) of a named Base value.
	KindPercentOfBase Kind = "percent_of_base"
	// KindFixedPerUnit is a fixed unit amount (FixedAmount); the number of units
	// is carried as the line Quantity by the caller (e.g. stamp duty:
	// 500 per unit × pages × copies). Returns the per-unit price.
	KindFixedPerUnit Kind = "fixed_per_unit"
	// KindOperatorInput is an operator-entered (negotiated) amount, e.g. key
	// money / pas-de-porte. Returns OperatorAmount as the unit price.
	KindOperatorInput Kind = "operator_input"
	// KindFixedPerPrepaidMonth is a fixed MONTHLY amount billed for each prepaid
	// month on the first invoice (recurring rental charges / "charges locatives"
	// collected up front alongside the advance rent). Like KindFixedPerUnit it
	// returns the per-unit (per-month) price; the caller sets Quantity = prepaid
	// months.
	KindFixedPerPrepaidMonth Kind = "fixed_per_prepaid_month"
)

// Base names the value a KindPercentOfBase rate is applied to. Closed set.
type Base string

const (
	BaseMonthlyRent                 Base = "monthly_rent"
	BaseMonthlyRentTimesLeaseMonths Base = "monthly_rent_times_lease_months"
	BaseAnnualRent                  Base = "annual_rent" // monthly_rent × 12
	BaseInvoiceTotal                Base = "invoice_total"
)

// Input carries the resolved values a single line needs. All money is minor
// units.
//   - KindFixed / KindFixedPerUnit: FixedAmount (unit price).
//   - KindPercentOfMonthlyRent: RateBP + MonthlyRent.
//   - KindPercentOfBase: RateBP + Base (+ MonthlyRent / LeaseMonths / InvoiceTotal
//     depending on the base).
//   - KindOperatorInput: OperatorAmount.
type Input struct {
	Kind        Kind
	Currency    string
	FixedAmount int64 // minor units (KindFixed, KindFixedPerUnit unit price)
	RateBP      int   // basis points, e.g. 5000 = 50% (percent kinds)
	MonthlyRent int64 // minor units (percent base = monthly_rent)

	// KindPercentOfBase
	Base         Base
	LeaseMonths  int   // base = monthly_rent_times_lease_months
	InvoiceTotal int64 // base = invoice_total

	// KindOperatorInput
	OperatorAmount int64
}

// Calculate returns the per-unit amount for one line.
func Calculate(in Input) (sharedDomain.Money, error) {
	if in.Currency == "" {
		return sharedDomain.Money{}, fmt.Errorf("feecalc: currency is required")
	}

	switch in.Kind {
	case KindFixed, KindFixedPerUnit, KindFixedPerPrepaidMonth:
		if in.FixedAmount < 0 {
			return sharedDomain.Money{}, fmt.Errorf("feecalc: fixed amount must be non-negative, got %d", in.FixedAmount)
		}
		return sharedDomain.Money{Amount: in.FixedAmount, Currency: in.Currency}, nil

	case KindPercentOfMonthlyRent:
		return percentOf(in.MonthlyRent, in.RateBP, in.Currency)

	case KindPercentOfBase:
		base, err := resolveBase(in)
		if err != nil {
			return sharedDomain.Money{}, err
		}
		return percentOf(base, in.RateBP, in.Currency)

	case KindOperatorInput:
		if in.OperatorAmount < 0 {
			return sharedDomain.Money{}, fmt.Errorf("feecalc: operator amount must be non-negative, got %d", in.OperatorAmount)
		}
		return sharedDomain.Money{Amount: in.OperatorAmount, Currency: in.Currency}, nil

	default:
		return sharedDomain.Money{}, fmt.Errorf("feecalc: unknown calc kind %q", in.Kind)
	}
}

// percentOf computes base × rateBP / 10_000 with integer minor-unit math
// (truncates toward zero).
func percentOf(base int64, rateBP int, currency string) (sharedDomain.Money, error) {
	if rateBP < 0 {
		return sharedDomain.Money{}, fmt.Errorf("feecalc: rate_bp must be non-negative, got %d", rateBP)
	}
	if base < 0 {
		return sharedDomain.Money{}, fmt.Errorf("feecalc: percent base must be non-negative, got %d", base)
	}
	return sharedDomain.Money{Amount: (base * int64(rateBP)) / 10_000, Currency: currency}, nil
}

// resolveBase returns the minor-unit base value for a KindPercentOfBase input.
func resolveBase(in Input) (int64, error) {
	switch in.Base {
	case BaseMonthlyRent, "": // default to monthly_rent when unspecified
		return in.MonthlyRent, nil
	case BaseMonthlyRentTimesLeaseMonths:
		if in.LeaseMonths < 0 {
			return 0, fmt.Errorf("feecalc: lease_months must be non-negative, got %d", in.LeaseMonths)
		}
		return in.MonthlyRent * int64(in.LeaseMonths), nil
	case BaseAnnualRent:
		return in.MonthlyRent * 12, nil
	case BaseInvoiceTotal:
		return in.InvoiceTotal, nil
	default:
		return 0, fmt.Errorf("feecalc: unknown percent base %q", in.Base)
	}
}
