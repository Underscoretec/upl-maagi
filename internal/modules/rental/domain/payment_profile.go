// Package domain contains the core business types for the rental module.
//
// payment_profile.go defines the PaymentProfile umbrella struct (billing basis,
// payment frequency, due-day, overflow policy, first-payment configuration) and
// the platform-level defaults returned by DefaultPaymentProfile().
//
// Three-tier resolution (platform → tenant → lease) is performed by
// LeaseSettingsResolver in the application layer; this file only defines the
// types and their invariants.
package domain

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ─── BillingBasis ────────────────────────────────────────────────────────────

// BillingBasis describes when a rent payment is due relative to the period it
// covers.
//
//   - advance: due at the START of the covered period (common Ivorian model).
//     Rent for May is due on May 5.
//   - arrears: due at the END of the covered period.
//     Rent for May is due on June 5.
type BillingBasis string

const (
	// BillingBasisAdvance — payment is due at the start of the covered period.
	// Platform default (per Q1 decision — matches Ivorian operator practice).
	BillingBasisAdvance BillingBasis = "advance"

	// BillingBasisArrears — payment is due at the end of the covered period.
	BillingBasisArrears BillingBasis = "arrears"
)

// IsValid returns true when b is one of the two defined values.
func (b BillingBasis) IsValid() bool {
	return b == BillingBasisAdvance || b == BillingBasisArrears
}

// ─── DueDayOverflow ──────────────────────────────────────────────────────────

// DueDayOverflow controls what happens when the configured due-day does not
// exist in a given month (e.g., due_day=31 in February).
//
//   - clamp     ("roll_back")   → use the last real day of the month (Feb 28/29).
//   - next_month ("roll_forward") → spill to the 1st of the following month.
//
// This is a tenant-level setting only (not per-lease), per D7 decision.
type DueDayOverflow string

const (
	// DueDayOverflowClamp — use the last day of the month when due_day overflows.
	// Matches today's GetNextPaymentDate behaviour (lease_terms.go:294-298).
	DueDayOverflowClamp DueDayOverflow = "clamp"

	// DueDayOverflowNextMonth — spill to the 1st of the following month.
	DueDayOverflowNextMonth DueDayOverflow = "next_month"
)

// IsValid returns true when o is one of the two defined values.
func (o DueDayOverflow) IsValid() bool {
	return o == DueDayOverflowClamp || o == DueDayOverflowNextMonth
}

// ─── FirstPaymentConfig ──────────────────────────────────────────────────────

// FirstPaymentConfig describes the three knobs that govern the one-time
// onboarding payment collected at lease creation time.
//
// Côte d'Ivoire convention (and the locked proposal): the first payment bundles
// N months of security deposit + M months of prepaid rent + named fee items.
// After the first payment is collected, the recurring schedule begins at month
// (M+1) — never overlapping with the prepaid months.
type FirstPaymentConfig struct {
	// DepositMonths is the number of monthly-rent multiples that form the
	// security deposit portion of the first payment.
	// Platform default: 2.
	DepositMonths int `json:"deposit_months"`

	// PrepaidRentMonths is the number of rent periods paid in advance at lease
	// creation. nil means "derive from the effective PaymentFrequency" — i.e.
	// use Frequency.MonthsPerPeriod() so that exactly one full cadence period
	// is prepaid (monthly→1, bimonthly→2, quarterly→3, …).
	//
	// Explicit 0 is valid: it means no prepaid rent for this lease.
	PrepaidRentMonths *int `json:"prepaid_rent_months,omitempty"`

	// FeeCodes is an ordered list of tenant fee-catalog codes to include in the
	// first payment (e.g. ["agency_fee", "inventory_fee"]). Each code must
	// exist in the tenant's FeeCatalog at lease-creation time; unknown codes
	// are rejected with UNKNOWN_FEE_CODE. An empty slice means no extra fees.
	FeeCodes []string `json:"fee_codes"`
}

// EffectivePrepaidRentMonths resolves the actual number of prepaid rent months
// for a given frequency.
//
// If PrepaidRentMonths is explicitly set (non-nil), that value is returned as-is
// (including 0 — "no prepaid rent"). If it is nil the cadence default is used:
// one full cadence period (e.g. 3 for quarterly, 6 for semi_annually).
func (f FirstPaymentConfig) EffectivePrepaidRentMonths(freq PaymentFrequency) int {
	if f.PrepaidRentMonths != nil {
		return *f.PrepaidRentMonths
	}
	return freq.MonthsPerPeriod()
}

// ─── PaymentProfile ──────────────────────────────────────────────────────────

// PaymentProfile is the umbrella struct grouping all cadence-related settings
// for a lease. Downstream services (schedule generator, statement aggregator,
// reminder service, late-fee computer, import processors) accept a single
// PaymentProfile argument instead of five disconnected fields.
//
// The struct is persisted as JSONB in two locations:
//   - tenant_settings.lease_defaults.payment_profile  (tenant-level defaults)
//   - rental.leases.settings.payment_profile           (per-lease sparse override)
//
// Never read either column directly — use LeaseSettingsResolver.Resolve() to
// obtain the effective merged value.
type PaymentProfile struct {
	// Basis determines whether rent is due at the start (advance) or end
	// (arrears) of the covered period.
	Basis BillingBasis `json:"basis"`

	// Frequency is the payment cadence: monthly, bimonthly, quarterly,
	// quadrimonthly, semi_annually, or annually.
	Frequency PaymentFrequency `json:"frequency"`

	// DueDay is the day-of-month on which rent is due (1-28 for cross-month
	// safety; up to 31 with overflow policy). The sentinel value 0 is reserved
	// for "last day of month" (not yet used in v1).
	DueDay int `json:"due_day"`

	// DueDayOverflow controls what happens when DueDay does not exist in a
	// given month. Tenant-level only; not overridable per-lease (D7).
	DueDayOverflow DueDayOverflow `json:"due_day_overflow"`

	// FirstPayment holds the three first-payment knobs (deposit months, prepaid
	// rent months, fee codes).
	FirstPayment FirstPaymentConfig `json:"first_payment"`

	// GraceDays is the number of calendar days after DueDay before a payment
	// is treated as late. Renders as `late_after = due_date + grace_days` on
	// the payment table; overdue status logic uses this composed date, not
	// DueDay alone.
	//
	// Pointer-vs-int: nil means "not set at this tier" — the resolver falls
	// through to the platform default. Explicit 0 is valid and distinct: it
	// means "due day = late day", which is today's legacy semantics. New
	// tenants typically set 4-5 (matching the Ivorian "due 1st, late after
	// 5th" convention).
	GraceDays *int `json:"grace_days,omitempty"`

	// LeadTimeDays is how many calendar days BEFORE a period's due date the
	// rolling generator issues that period's recurring invoice (the agency's
	// "~2 weeks ahead"). The invoice-first go-forward flow materialises only the
	// next obligation; this knob decides when "next" becomes due-soon enough to
	// issue.
	//
	// Pointer-vs-int: nil means "not set at this tier" — the resolver falls
	// through to the platform default (DefaultLeadTimeDays). Explicit 0 is valid
	// and distinct: it means "issue on the due date itself" (no lead time).
	LeadTimeDays *int `json:"lead_time_days,omitempty"`
}

// DefaultLeadTimeDays is the platform-level lead time for rolling invoice
// generation when no tenant or lease override is set — the "~2 weeks ahead"
// the agencies asked for.
const DefaultLeadTimeDays = 14

// EffectiveGraceDays returns the number of grace days for this profile,
// treating a nil pointer as 0 (preserving legacy "due_day = late_day"
// behaviour for any row that doesn't have grace_days set).
func (p PaymentProfile) EffectiveGraceDays() int {
	if p.GraceDays == nil {
		return 0
	}
	return *p.GraceDays
}

// EffectiveLeadTimeDays returns the rolling-generation lead time for this
// profile, falling back to DefaultLeadTimeDays when the pointer is nil (not set
// at any tier). Explicit 0 is honoured (issue on the due date).
func (p PaymentProfile) EffectiveLeadTimeDays() int {
	if p.LeadTimeDays == nil {
		return DefaultLeadTimeDays
	}
	return *p.LeadTimeDays
}

// Validate checks that all fields of the profile are within their permitted
// ranges. Returns a descriptive error for the first violation found.
func (p PaymentProfile) Validate() error {
	if !p.Basis.IsValid() {
		return fmt.Errorf("invalid billing_basis %q: must be %q or %q",
			p.Basis, BillingBasisAdvance, BillingBasisArrears)
	}

	if !p.Frequency.IsValid() {
		return errors.New("invalid payment_frequency: must be one of monthly, bimonthly, quarterly, quadrimonthly, semi_annually, annually")
	}

	// due_day: 1-31 are permitted; 0 is the "last day of month" sentinel
	// (reserved for future use but valid to store).
	if p.DueDay < 0 || p.DueDay > 31 {
		return fmt.Errorf("due_day must be between 0 and 31, got %d", p.DueDay)
	}

	if !p.DueDayOverflow.IsValid() {
		return fmt.Errorf("invalid due_day_overflow %q: must be %q or %q",
			p.DueDayOverflow, DueDayOverflowClamp, DueDayOverflowNextMonth)
	}

	if p.FirstPayment.DepositMonths < 0 {
		return fmt.Errorf("first_payment.deposit_months cannot be negative, got %d",
			p.FirstPayment.DepositMonths)
	}

	if p.FirstPayment.PrepaidRentMonths != nil && *p.FirstPayment.PrepaidRentMonths < 0 {
		return fmt.Errorf("first_payment.prepaid_rent_months cannot be negative, got %d",
			*p.FirstPayment.PrepaidRentMonths)
	}

	// grace_days: 0 = "due day == late day" (legacy semantics); upper bound
	// 31 matches due_day's range so the composed late_after always lands
	// within the next-month window. Use overflow-policy aware late_after
	// computation downstream when the sum exceeds the month's day count.
	if p.GraceDays != nil && (*p.GraceDays < 0 || *p.GraceDays > 31) {
		return fmt.Errorf("grace_days must be between 0 and 31, got %d", *p.GraceDays)
	}

	// lead_time_days: 0 = "issue on the due date"; upper bound 90 keeps the
	// generator from materialising obligations more than a quarter ahead.
	if p.LeadTimeDays != nil && (*p.LeadTimeDays < 0 || *p.LeadTimeDays > 90) {
		return fmt.Errorf("lead_time_days must be between 0 and 90, got %d", *p.LeadTimeDays)
	}

	return nil
}

// ─── Platform defaults ───────────────────────────────────────────────────────

// ─── LeaseSettings ───────────────────────────────────────────────────────────

// LeaseSettings is the sparse per-lease override stored in the
// rental.leases.settings JSONB column. It carries only fields that differ from
// the tenant default — absent fields inherit from the tenant layer via
// LeaseSettingsResolver.Resolve().
//
// A nil pointer value on the Lease struct means the column is SQL NULL — the
// lease has no overrides at all and inherits the full tenant (or platform)
// defaults. LeaseSettingsResolver handles nil correctly.
//
// Field semantics are identical to the corresponding fields in PaymentProfile.
// Consumers must always go through LeaseSettingsResolver — never read this
// struct directly.
type LeaseSettings struct {
	// PaymentProfile carries the sparse payment profile override. nil means
	// "no override at this level — inherit from tenant entirely". A non-nil
	// pointer with a partial PaymentProfile is merged field-by-field with the
	// tenant override by the resolver.
	PaymentProfile *PaymentProfile `json:"payment_profile,omitempty"`

	// FirstPayment carries the per-lease first-invoice inputs that have no
	// tenant-level equivalent (negotiated per lease): catalog fee quantity /
	// amount overrides and the direct-lease "no first invoice" marker. nil means
	// none. Lease-only (L3): stored in the entity config store next to the
	// payment-profile delta, never part of the L0→L2 resolution. One-time custom
	// fees and discounts are NOT here: they live in RentalConditions.Fees.OneTimeFees.
	FirstPayment *FirstPaymentInputs `json:"first_payment,omitempty"`

	// ClearStoredOverrides marks a settings replacement that DROPS overrides the lease had: the store
	// sync must then write the clears even though no value differs from the inherited default. Set by
	// the lease service when it replaces settings; never serialized.
	ClearStoredOverrides bool `json:"-"`
}

// FirstPaymentInputs are the per-lease first-invoice inputs (see LeaseSettings.FirstPayment).
type FirstPaymentInputs struct {
	// FeeQuantities overrides a catalog fee's unit quantity by fee code (e.g. the
	// stamp-duty page count).
	FeeQuantities map[string]float64 `json:"fee_quantities,omitempty"`

	// FeeAmounts overrides a catalog fee's fixed unit amount by fee code, in minor
	// units. For an operator_input fee (e.g. key money) it IS the amount: the fee
	// is composed only when an amount is supplied here.
	FeeAmounts map[string]int64 `json:"fee_amounts,omitempty"`

	// Skip marks a direct lease (migration / already-running): no first invoice
	// is generated; billing starts with the first rent period.
	Skip bool `json:"skip,omitempty"`
}

// Validate checks the per-lease first-payment inputs. nil is valid (no inputs).
func (in *FirstPaymentInputs) Validate() error {
	if in == nil {
		return nil
	}
	for code, q := range in.FeeQuantities {
		if strings.TrimSpace(code) == "" {
			return fmt.Errorf("first_payment.fee_quantities: empty fee code")
		}
		if q < 0 {
			return fmt.Errorf("first_payment.fee_quantities[%s] must be non-negative, got %v", code, q)
		}
	}
	for code, a := range in.FeeAmounts {
		if strings.TrimSpace(code) == "" {
			return fmt.Errorf("first_payment.fee_amounts: empty fee code")
		}
		if a < 0 {
			return fmt.Errorf("first_payment.fee_amounts[%s] must be non-negative, got %d", code, a)
		}
	}
	return nil
}

// Scan implements sql.Scanner so GORM can read the JSONB column into
// *LeaseSettings. Handles nil (SQL NULL) and both []byte / string variants
// returned by the pq driver.
func (ls *LeaseSettings) Scan(value any) error {
	if value == nil {
		// SQL NULL → zero-value struct (no overrides)
		*ls = LeaseSettings{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("LeaseSettings.Scan: unsupported type %T", value)
	}

	return json.Unmarshal(bytes, ls)
}

// Value implements driver.Valuer so GORM serialises *LeaseSettings to JSONB.
func (ls LeaseSettings) Value() (driver.Value, error) {
	return json.Marshal(ls)
}

// ensure compile-time interface satisfaction
var _ sql.Scanner = (*LeaseSettings)(nil)

// ─── Platform defaults ───────────────────────────────────────────────────────

// DefaultPaymentProfile returns the hard-coded platform-level defaults.
//
// Per the locked proposal (Q1 + D1–D7):
//   - basis: advance (matches Ivorian operator practice)
//   - frequency: monthly
//   - due_day: 1 (matches today's LeaseTerms default)
//   - due_day_overflow: clamp (matches today's GetNextPaymentDate behaviour)
//   - first_payment.deposit_months: 2
//   - first_payment.prepaid_rent_months: nil → cadence-derived (1 for monthly)
//   - first_payment.fee_codes: empty
//
// LeaseSettingsResolver uses this as tier 0 — the fallback when neither tenant
// nor lease carries an override for a given field.
func DefaultPaymentProfile() PaymentProfile {
	leadTime := DefaultLeadTimeDays
	return PaymentProfile{
		Basis:          BillingBasisAdvance,
		Frequency:      PaymentFrequencyMonthly,
		DueDay:         1,
		DueDayOverflow: DueDayOverflowClamp,
		FirstPayment: FirstPaymentConfig{
			DepositMonths:     2,
			PrepaidRentMonths: nil, // cadence-derived → 1 for monthly
			FeeCodes:          []string{},
		},
		LeadTimeDays: &leadTime, // platform default: ~2 weeks ahead
	}
}
