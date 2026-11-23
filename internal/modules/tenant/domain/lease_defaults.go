// Package domain (tenant) — lease_defaults.go
//
// This file defines the LeaseDefaults sub-object that lives under
// TenantSettings.LeaseDefaults, and the CatalogFee type that appears in the
// fee_catalog array inside LeaseDefaults.
//
// # Why no direct import of rentalDomain
//
// Tenant must NOT depend on the rental module (rental already depends on
// tenant for IDs). To avoid a circular import we define a mirror struct
// approach: PaymentProfileSnapshot mirrors the JSON shape of
// rentalDomain.PaymentProfile and FirstPaymentConfigSnapshot mirrors
// rentalDomain.FirstPaymentConfig, with identical field names and JSON tags.
// The rental-side LeaseSettingsResolver converts the snapshot to its native
// PaymentProfile type via a small adapter (SmallAdapterToPaymentProfile
// lives in the rental application layer — outside the tenant package).
// This keeps type-safety inside each module without coupling them at compile
// time.
//
// # CatalogFee
//
// CatalogFee is tenant-level-only: leases reference fee entries by Code and
// never duplicate translation strings or amounts into their per-lease settings.
// Snapshot resolution at lease-creation time joins the catalog and freezes
// labels + amounts into rental.lease_first_payments.snapshot.
//
// # Platform-default fee catalog
//
// DefaultFeeCatalog() returns the Ivorian baseline entries pre-seeded with
// French and English translations. Wiring this into the tenant-creation flow
// is out of scope for Wave 1C (deferred to Wave 1E / an operations runbook).
package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// ─── Mirror structs (avoiding circular import) ────────────────────────────────

// FirstPaymentConfigSnapshot mirrors rentalDomain.FirstPaymentConfig with
// identical JSON field names. The rental LeaseSettingsResolver converts from
// this type to its own FirstPaymentConfig at the module boundary.
type FirstPaymentConfigSnapshot struct {
	DepositMonths     int    `json:"deposit_months"`
	PrepaidRentMonths *int   `json:"prepaid_rent_months,omitempty"`
	FeeCodes          []string `json:"fee_codes"`
}

// RenewalProfileSnapshot is a country pack's L1 contribution to the renewal knobs
// (billing.renewal.*). Pointers/nil mean "no L1 contribution" (fall through to L0).
// It mirrors the wire shape of config.defaults.renewal in the country pack JSON.
type RenewalProfileSnapshot struct {
	RecollectDeposit  *bool    `json:"recollect_deposit,omitempty"`
	AdvanceRentMonths *int     `json:"advance_rent_months,omitempty"`
	FeeCodes          []string `json:"fee_codes,omitempty"`
}

// PaymentProfileSnapshot mirrors rentalDomain.PaymentProfile with identical
// JSON field names (same wire format). The rental LeaseSettingsResolver
// converts from this type to its own PaymentProfile at the module boundary.
//
// Field semantics are identical to rentalDomain.PaymentProfile — see that
// type's godoc for full documentation.
type PaymentProfileSnapshot struct {
	Basis          string                     `json:"basis"`
	Frequency      string                     `json:"frequency"`
	DueDay         int                        `json:"due_day"`
	DueDayOverflow string                     `json:"due_day_overflow"`
	FirstPayment   FirstPaymentConfigSnapshot `json:"first_payment"`

	// GraceDays mirrors rentalDomain.PaymentProfile.GraceDays.
	// Pointer-nil = "no tenant-level grace_days set; inherit platform default".
	// Pointer-*0 = "no grace period" (explicit override).
	GraceDays *int `json:"grace_days,omitempty"`

	// LeadTimeDays mirrors rentalDomain.PaymentProfile.LeadTimeDays — how many
	// days before a period's due date the rolling generator issues its invoice.
	// Pointer-nil = "inherit platform default (DefaultLeadTimeDays)".
	// Pointer-*0 = "issue on the due date" (explicit override).
	LeadTimeDays *int `json:"lead_time_days,omitempty"`
}

// ─── CatalogFee ───────────────────────────────────────────────────────────────

// catalogFeeCodeRegexp validates fee codes: must start with a lowercase letter
// and contain only lowercase letters, digits, and underscores; length 3-41.
var catalogFeeCodeRegexp = regexp.MustCompile(`^[a-z][a-z0-9_]{2,40}$`)

// CatalogFee defines one entry in the tenant's fee catalog.
//
// Leases reference fees by Code only (never embedding translation strings or
// amounts in per-lease settings). At lease-creation time the resolver joins
// the catalog and freezes a snapshot into rental.lease_first_payments.snapshot.
type CatalogFee struct {
	// Code is the stable machine identifier (e.g. "agency_fee").
	// Must match ^[a-z][a-z0-9_]{2,40}$.
	Code string `json:"code"`

	// Translations maps locale codes to human-readable labels.
	// At least one of "en" or "fr" must be present.
	Translations map[string]string `json:"translations"`

	// DefaultAmount is the amount as a decimal string (e.g. "50000").
	// For kind=percent_of_monthly_rent this is the basis-points value
	// (e.g. "10000" = 100%).
	DefaultAmount string `json:"default_amount"`

	// Currency is the ISO 4217 currency code (e.g. "XOF", "EUR").
	Currency string `json:"currency"`

	// DefaultKind is the calculation kind: "fixed", "percent_of_monthly_rent",
	// "percent_of_base", "fixed_per_unit", or "operator_input" (see feecalc).
	DefaultKind string `json:"default_kind"`

	// ─── G5 fee-composition fields (all optional; back-compat) ───────────────

	// Base names the value a percent_of_base rate applies to:
	// "monthly_rent" (default), "monthly_rent_times_lease_months", "invoice_total".
	Base string `json:"base,omitempty"`

	// DefaultQuantity is the line quantity for fixed_per_unit fees (e.g. stamp
	// duty pages × copies). Defaults to 1 when unset.
	DefaultQuantity float64 `json:"default_quantity,omitempty"`

	// CommissionEligible / Taxable / Refundable are line flags carried onto the
	// composed invoice item.
	CommissionEligible bool `json:"commission_eligible,omitempty"`
	Taxable            bool `json:"taxable,omitempty"`
	Refundable         bool `json:"refundable,omitempty"`

	// DisplayOrder controls line ordering on the invoice.
	DisplayOrder int `json:"display_order,omitempty"`

	// Category is an optional grouping (e.g. "onboarding", "regulatory").
	Category string `json:"category,omitempty"`

	// AppliesWhen is the raw applies_when predicate (closed vocabulary — parsed
	// into customizations.Predicate by the composition resolver). Absent =
	// applies unconditionally.
	AppliesWhen json.RawMessage `json:"applies_when,omitempty"`
}

// Validate checks that every field of the CatalogFee is within its permitted
// range. Returns the first validation error found, or nil.
func (cf CatalogFee) Validate() error {
	if !catalogFeeCodeRegexp.MatchString(cf.Code) {
		return fmt.Errorf("catalog_fee.code %q is invalid: must match ^[a-z][a-z0-9_]{2,40}$", cf.Code)
	}

	if len(cf.Translations) == 0 {
		return fmt.Errorf("catalog_fee %q: translations must contain at least one of \"en\" or \"fr\"", cf.Code)
	}
	hasValidLocale := false
	for _, locale := range []string{"en", "fr"} {
		if v, ok := cf.Translations[locale]; ok && strings.TrimSpace(v) != "" {
			hasValidLocale = true
			break
		}
	}
	if !hasValidLocale {
		return fmt.Errorf("catalog_fee %q: translations must contain at least one of \"en\" or \"fr\" with a non-empty value", cf.Code)
	}

	if strings.TrimSpace(cf.DefaultAmount) == "" {
		return fmt.Errorf("catalog_fee %q: default_amount is required", cf.Code)
	}
	// Validate the string is parseable as a non-negative decimal. We use a simple
	// check rather than importing math/big to keep the dependency light.
	if !isValidDecimalString(cf.DefaultAmount) {
		return fmt.Errorf("catalog_fee %q: default_amount %q is not a valid decimal number", cf.Code, cf.DefaultAmount)
	}

	if len(cf.Currency) != 3 || strings.ToUpper(cf.Currency) != cf.Currency {
		return fmt.Errorf("catalog_fee %q: currency must be a 3-character uppercase ISO 4217 code (e.g. \"XOF\"), got %q", cf.Code, cf.Currency)
	}

	switch cf.DefaultKind {
	case "fixed", "percent_of_monthly_rent", "percent_of_base", "fixed_per_unit", "operator_input", "fixed_per_prepaid_month":
		// valid
	default:
		return fmt.Errorf("catalog_fee %q: default_kind must be one of fixed|percent_of_monthly_rent|percent_of_base|fixed_per_unit|operator_input|fixed_per_prepaid_month, got %q", cf.Code, cf.DefaultKind)
	}

	if cf.DefaultKind == "percent_of_base" {
		switch cf.Base {
		case "", "monthly_rent", "monthly_rent_times_lease_months", "annual_rent", "invoice_total":
			// valid ("" defaults to monthly_rent)
		default:
			return fmt.Errorf("catalog_fee %q: base must be one of monthly_rent|monthly_rent_times_lease_months|annual_rent|invoice_total, got %q", cf.Code, cf.Base)
		}
	}

	return nil
}

// isValidDecimalString returns true when s represents a non-negative decimal
// number (digits with an optional single decimal point, no sign).
func isValidDecimalString(s string) bool {
	if s == "" {
		return false
	}
	dotSeen := false
	for _, ch := range s {
		switch {
		case ch >= '0' && ch <= '9':
			// digit — ok
		case ch == '.' && !dotSeen:
			dotSeen = true
		default:
			return false
		}
	}
	return true
}

// ─── LeaseDefaults ────────────────────────────────────────────────────────────

// LeaseDefaults is the JSONB sub-object stored under
// TenantSettings.LeaseDefaults ("lease_defaults" JSON key). It carries the
// tenant-level payment profile and the fee catalog.
//
// Keep this as a sibling of TenantSettings.Accounting (owner-side policy) to
// maintain separate read paths: the schedule generator + lease lifecycle only
// need LeaseDefaults, while the owner statement aggregator only needs Accounting.
type LeaseDefaults struct {
	// PaymentProfile holds cadence-related defaults for new leases. nil means
	// "no tenant-level override — fall through to platform defaults".
	PaymentProfile *PaymentProfileSnapshot `json:"payment_profile,omitempty"`

	// FeeCatalog is the ordered list of fee definitions for this tenant.
	// Leases reference catalog entries by Code only.
	FeeCatalog []CatalogFee `json:"fee_catalog,omitempty"`

	// StatementDayOfMonth drives the per-tenant Temporal Schedule that fires
	// the monthly StatementWorkflow. Valid values: 1..28 (avoiding 29-31
	// because not every month has them; the tenant's PaymentProfile.DueDay
	// uses the same range with a different fallback semantics). Default 5
	// — meaning statements fire on the 5th of each month, giving renters
	// the first 4 days of the month to make their payment so the statement
	// reflects up-to-date receipts.
	//
	// Zero value (legacy rows pre-migration 20260609143500) means "fall
	// through to the default 5". The bootstrap Schedule reconciler
	// applies that default at read time so the JSON serialization stays
	// optional and old data still works.
	StatementDayOfMonth int `json:"statement_day_of_month,omitempty"`
}

// EffectiveStatementDayOfMonth returns the day of month the
// StatementWorkflow Schedule should fire on, applying the default 5
// when the stored value is the zero value or out of the safe 1..28
// range.
func (ld LeaseDefaults) EffectiveStatementDayOfMonth() int {
	d := ld.StatementDayOfMonth
	if d < 1 || d > 28 {
		return 5
	}
	return d
}

// ValidateFeeCatalog validates every entry in the FeeCatalog and checks that
// all Codes are unique. Returns the first error found, or nil.
func (ld LeaseDefaults) ValidateFeeCatalog() error {
	seen := make(map[string]struct{}, len(ld.FeeCatalog))
	for i, fee := range ld.FeeCatalog {
		if err := fee.Validate(); err != nil {
			return fmt.Errorf("fee_catalog[%d]: %w", i, err)
		}
		if _, dup := seen[fee.Code]; dup {
			return fmt.Errorf("fee_catalog: duplicate code %q at index %d", fee.Code, i)
		}
		seen[fee.Code] = struct{}{}
	}
	return nil
}

// LookupFee returns the CatalogFee with the given code, or an error if the
// code is not present in the catalog.
func (ld LeaseDefaults) LookupFee(code string) (CatalogFee, error) {
	for _, fee := range ld.FeeCatalog {
		if fee.Code == code {
			return fee, nil
		}
	}
	return CatalogFee{}, fmt.Errorf("fee code %q not found in catalog", code)
}

// ErrFeeCatalogCodeNotFound is the sentinel returned when a fee code lookup
// fails. Callers in the rental module should match on this error to emit the
// UNKNOWN_FEE_CODE error code to the API layer.
var ErrFeeCatalogCodeNotFound = errors.New("fee code not found in catalog")

// ─── Platform-default fee catalog (Ivorian baseline) ─────────────────────────

// DefaultFeeCatalog returns the three baseline fee entries for new Ivorian
// tenants. Both FR and EN translations are provided.
//
// Wiring this into the tenant-creation flow (so new tenants auto-receive these
// entries) is deferred to Wave 1E / an operations runbook. For Wave 1C the
// function is defined here so the resolver and import processor can reference
// it as the platform default when the tenant catalog is empty.
func DefaultFeeCatalog() []CatalogFee {
	return []CatalogFee{
		{
			Code: "agency_fee",
			Translations: map[string]string{
				"fr": "Frais d'agence",
				"en": "Agency fee",
			},
			DefaultAmount: "50000",
			Currency:      "XOF",
			DefaultKind:   "fixed",
		},
		{
			Code: "registration_fee",
			Translations: map[string]string{
				"fr": "Frais d'enregistrement",
				"en": "Registration fee",
			},
			DefaultAmount: "25000",
			Currency:      "XOF",
			DefaultKind:   "fixed",
		},
		{
			Code: "notary_fee",
			Translations: map[string]string{
				"fr": "Frais de notaire",
				"en": "Notary fee",
			},
			DefaultAmount: "30000",
			Currency:      "XOF",
			DefaultKind:   "fixed",
		},
	}
}
