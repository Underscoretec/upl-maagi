// Package services contains the application-layer use cases for the rental
// module. This file implements the LeaseSettingsResolver which performs the
// three-tier default resolution (platform → tenant → lease) for PaymentProfile
// settings, producing an effective PaymentProfile that all downstream services
// consume.
//
// Design principle (per proposal §Common foundation):
//   - Never duplicate values. Tenant defaults live once; lease overrides hold
//     only the delta. Render the effective config at read time via the resolver.
//   - Platform defaults are hard-coded in domain.DefaultPaymentProfile().
//   - Tenant and lease overrides are passed as *PaymentProfile (nil = "this
//     tier has no override — inherit entirely from the layer below").
//   - For inner struct FirstPaymentConfig, each leaf field is resolved
//     independently so a tenant can override only deposit_months without
//     resetting fee_codes.
//
// Fee code resolution (BuildFirstPaymentSnapshot) is a stub in Wave 1B.
// The FeeCatalogReader port and full resolution are wired in Wave 1C/1E.
package services

import (
	"context"
	"fmt"

	rentaldomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

// ─── Resolver ────────────────────────────────────────────────────────────────

// LeaseSettingsResolver walks the three override tiers and returns a fully
// resolved PaymentProfile.
//
// Usage:
//
//	resolver := NewLeaseSettingsResolver()
//	profile := resolver.Resolve(tenantOverride, leaseOverride)
//
// Both tenantOverride and leaseOverride may be nil. nil means "use the tier
// below for all fields". A non-nil pointer with a zero-value field means "this
// tier explicitly sets the field to its zero value" — because Go cannot
// distinguish between an absent field and a zero-value field in a plain struct.
//
// For Wave 1B, tenant and lease overrides are passed directly as *PaymentProfile.
// Wave 1C will add the database read (GetLeaseDefaults / lease.Settings) and
// expose the full Resolve(ctx, tenantID, leaseID) signature.
type LeaseSettingsResolver struct{}

// NewLeaseSettingsResolver constructs a resolver. No dependencies are needed
// in Wave 1B — fee-catalog lookup is stubbed.
func NewLeaseSettingsResolver() *LeaseSettingsResolver {
	return &LeaseSettingsResolver{}
}

// Resolve merges the four tiers and returns the effective PaymentProfile.
//
//   - platformDefault is the authoritative platform fallback / L0
//     (call domain.DefaultPaymentProfile() for production code).
//   - countryOverride is the L1 country-pack payment_profile, or nil. The
//     caller reads it from the tenant's regulatory profile (via the country
//     pack reader) and converts the snapshot with SnapshotToPaymentProfile.
//   - tenantOverride is the tenant's lease_defaults.payment_profile (L2), or nil.
//   - leaseOverride is the lease's settings.payment_profile (L3), or nil.
//
// Resolution is field-by-field, leaf-by-leaf:
//  1. Start from platformDefault.
//  2. For each non-zero field in countryOverride (if non-nil), replace the field.
//  3. For each non-zero field in tenantOverride (if non-nil), replace again.
//  4. For each non-zero field in leaseOverride (if non-nil), replace again.
//
// "Non-zero" for string/int fields means != ""/0. For FirstPaymentConfig.PrepaidRentMonths
// (*int), nil in the override means "do not override", a non-nil pointer
// (including *0) means "override with this value".
//
// DueDayOverflow is a tenant-level-only field (D7): a leaseOverride that
// carries a non-zero DueDayOverflow is accepted but the design intent is that
// it should not be set at the per-lease level. The resolver does not enforce
// this policy — validation at the API layer should reject it.
func (r *LeaseSettingsResolver) Resolve(
	platformDefault rentaldomain.PaymentProfile,
	countryOverride *rentaldomain.PaymentProfile,
	tenantOverride *rentaldomain.PaymentProfile,
	leaseOverride *rentaldomain.PaymentProfile,
) rentaldomain.PaymentProfile {
	// Uses the generic internal/shared/customizations.Resolve[T]. The country,
	// tenant, and lease override pointers become the L1, L2, and L3 layers via
	// closures that yield them directly (no I/O) — the caller performs the reads
	// (country pack, tenant lease_defaults, lease settings) and passes the
	// results in. A nil pointer means "this tier contributes nothing" and the
	// generic resolver skips it cleanly, so the effective order is always
	// L0(platform) → L1(country) → L2(tenant) → L3(lease).
	//
	// Resolve never returns an error here because all layers are pure closures
	// over the in-memory arguments. The error in the Resolve signature is for
	// the generic case; we discard it locally and preserve the existing
	// exception-free API for callers.
	spec := customizations.Spec[rentaldomain.PaymentProfile]{
		Initial: platformDefault,
		Layers: []customizations.LayerFunc[rentaldomain.PaymentProfile]{
			yieldProfile(countryOverride),
			yieldProfile(tenantOverride),
			yieldProfile(leaseOverride),
		},
		Merge: mergeProfile,
		Name:  "billing.payment_schedule",
	}
	result, err := customizations.Resolve(context.Background(), spec)
	if err != nil {
		// Unreachable in practice — closures over in-memory args don't
		// fail. Preserve the original behavior (return platformDefault)
		// if a future refactor accidentally introduces an error path.
		return platformDefault
	}
	return result
}

// yieldProfile wraps a *PaymentProfile into a LayerFunc. A nil pointer
// becomes a layer that contributes nothing (the generic resolver skips
// it cleanly), matching the existing "nil = inherit" semantics.
func yieldProfile(p *rentaldomain.PaymentProfile) customizations.LayerFunc[rentaldomain.PaymentProfile] {
	return func(context.Context) (*rentaldomain.PaymentProfile, error) {
		return p, nil
	}
}

// mergeProfile applies non-zero fields from override onto base, returning a
// new PaymentProfile. The merge is shallow at the top level and then recurses
// into FirstPaymentConfig field-by-field.
func mergeProfile(base, override rentaldomain.PaymentProfile) rentaldomain.PaymentProfile {
	result := base

	if override.Basis != "" {
		result.Basis = override.Basis
	}
	if override.Frequency != "" {
		result.Frequency = override.Frequency
	}
	if override.DueDay != 0 {
		result.DueDay = override.DueDay
	}
	if override.DueDayOverflow != "" {
		result.DueDayOverflow = override.DueDayOverflow
	}

	// GraceDays is a pointer (nil means "keep base"). Explicit *0 is a valid
	// override meaning "no grace period" (legacy due_day == late_day
	// semantics). Same semantics as FirstPayment.PrepaidRentMonths.
	if override.GraceDays != nil {
		result.GraceDays = override.GraceDays
	}

	// LeadTimeDays: pointer with the same "nil = keep base, explicit *0 = no
	// lead time" semantics as GraceDays. Copy the value to avoid aliasing the
	// override's pointer into the merged result.
	if override.LeadTimeDays != nil {
		v := *override.LeadTimeDays
		result.LeadTimeDays = &v
	}

	result.FirstPayment = mergeFirstPayment(result.FirstPayment, override.FirstPayment)

	return result
}

// mergeFirstPayment merges FirstPaymentConfig fields from override into base.
// Each leaf is merged independently:
//   - DepositMonths: override replaces base when > 0 (explicit 0 means "keep base").
//     If a tenant explicitly wants 0 deposit months, use *int via a wrapper — this
//     is a v1 limitation noted in the proposal.
//   - PrepaidRentMonths (*int): nil in override → keep base; non-nil → replace.
//     This handles the critical three-tier semantics: nil means "do not override".
//   - FeeCodes: non-nil (even empty) slice in override replaces base. nil slice
//     means "do not override". Since FirstPaymentConfig.FeeCodes is []string (not
//     *[]string), we cannot distinguish nil from empty; use length==0 as "inherit"
//     and rely on the API layer to set fee_codes=[] explicitly when the operator
//     wants to clear all fees.
//     NOTE: This means an empty FeeCodes override does NOT clear the base's
//     fee codes — that's a deliberate v1 trade-off. To override with empty,
//     the API layer must omit fee_codes from the sparse override and handle
//     clearing via a dedicated "clear fees" flag if ever needed (deferred).
func mergeFirstPayment(base, override rentaldomain.FirstPaymentConfig) rentaldomain.FirstPaymentConfig {
	result := base

	if override.DepositMonths > 0 {
		result.DepositMonths = override.DepositMonths
	}
	if override.PrepaidRentMonths != nil {
		// Copy the pointer value, not the pointer itself, to prevent aliasing.
		v := *override.PrepaidRentMonths
		result.PrepaidRentMonths = &v
	}
	if len(override.FeeCodes) > 0 {
		result.FeeCodes = append([]string(nil), override.FeeCodes...)
	}

	return result
}

// ─── Snapshot builder ─────────────────────────────────────────────────────────

// FirstPaymentSnapshotFee is one entry in the fees array of the first-payment
// snapshot. Shape matches the proposal §Where the first payment lives.
type FirstPaymentSnapshotFee struct {
	Code          string `json:"code"`
	LabelResolved string `json:"label_resolved"`
	Amount        string `json:"amount"`
	Kind          string `json:"kind"`
}

// BuildFirstPaymentSnapshot constructs the JSONB snapshot that is frozen at
// lease creation time and stored in rental.lease_first_payments.snapshot.
//
// Shape (per proposal):
//
//	{
//	  "deposit_months": 2,
//	  "prepaid_rent_months_resolved": 1,
//	  "monthly_rent": {"amount": "150000", "currency": "XOF"},
//	  "currency": "XOF",
//	  "fees": [
//	    {"code": "agency_fee", "label_resolved": "Frais d'agence", "amount": "75000", "kind": "one_time"},
//	    ...
//	  ]
//	}
//
// Parameters:
//   - profile: the fully-resolved PaymentProfile (from Resolve).
//   - leaseRent: the lease's MonthlyRent in minor units (domain.Money).
//   - locale: the preferred locale for fee label resolution ("fr" or "en").
//
// Fee codes are resolved against `catalog` (a code-keyed map, typically built
// via resolveFeeCatalogMap from a wired FeeCatalogReader): "fixed" and
// "percent_of_monthly_rent" kinds get their real resolved amount + locale-aware
// label (Phase 7 / wave-1e); a code absent from the catalog, or whose kind
// isn't resolved here, falls back to the zero-amount placeholder (buildFeeStubs)
// so lease creation never hard-fails on a catalog gap. Pass a nil/empty map to
// get the pre-Phase-7 stub behaviour unconditionally.
//
// `securityDeposit` is the canonical resolved deposit money for the lease
// (lease.SecurityDeposit at the point this is called). The snapshot also
// records `deposit_months` from the resolved profile as a provenance hint —
// it documents the tenant policy that drove the resolution, but
// `security_deposit` is the authoritative monetary value. The first-payment
// total is derived from `security_deposit + prepaid_months × monthly_rent
// + fees`, not from `deposit_months × monthly_rent` — see lease_service.go.
func BuildFirstPaymentSnapshot(
	profile rentaldomain.PaymentProfile,
	leaseRent domain.Money,
	securityDeposit domain.Money,
	locale string,
	catalog map[string]FeeCatalogEntry,
) map[string]any {
	prepaidMonths := profile.FirstPayment.EffectivePrepaidRentMonths(profile.Frequency)

	fees := buildFees(profile.FirstPayment.FeeCodes, catalog, leaseRent, locale)

	snapshot := map[string]any{
		"deposit_months": profile.FirstPayment.DepositMonths, // policy hint that drove the resolution
		"security_deposit": map[string]any{ // canonical resolved amount
			"amount":   fmt.Sprintf("%d", securityDeposit.Amount),
			"currency": securityDeposit.Currency,
		},
		"prepaid_rent_months_resolved": prepaidMonths,
		"monthly_rent": map[string]any{
			"amount":   fmt.Sprintf("%d", leaseRent.Amount),
			"currency": leaseRent.Currency,
		},
		"currency": leaseRent.Currency,
		"fees":     fees,
	}

	return snapshot
}

// BuildFirstPaymentLineItems builds the typed line-items breakdown stored on
// the first-payment rent_payments row (Design A). One row each for the
// security deposit, the prepaid months (separately so receipts show "Mois 1
// — juillet 2026" style detail), and every fee code resolved against the
// (stub) catalog. The caller sums Amount across the returned slice to get
// the total.
//
// Fee codes are resolved against `catalog` (code-keyed; see
// resolveFeeCatalogMap) exactly as BuildFirstPaymentSnapshot does — pass
// nil/empty to get the pre-Phase-7 zero-amount stub for every fee code.
func BuildFirstPaymentLineItems(
	profile rentaldomain.PaymentProfile,
	leaseRent domain.Money,
	securityDeposit domain.Money,
	prepaidMonths int,
	locale string,
	catalog map[string]FeeCatalogEntry,
) []rentaldomain.LineItem {
	items := make([]rentaldomain.LineItem, 0, 2+prepaidMonths+len(profile.FirstPayment.FeeCodes))

	if securityDeposit.Amount > 0 {
		items = append(items, rentaldomain.LineItem{
			Code:      "security_deposit",
			Label:     firstPaymentLineLabel("security_deposit", locale),
			Quantity:  1,
			UnitPrice: securityDeposit.Amount,
			Amount:    securityDeposit.Amount,
			Kind:      "deposit",
		})
	}

	// One line per prepaid month so receipts can show "Loyer juillet, août…".
	// All months use the same per-month price (leaseRent); UI groups visually.
	for i := 0; i < prepaidMonths; i++ {
		items = append(items, rentaldomain.LineItem{
			Code:      fmt.Sprintf("prepaid_rent_month_%d", i+1),
			Label:     firstPaymentLineLabel(fmt.Sprintf("prepaid_rent_month_%d", i+1), locale),
			Quantity:  1,
			UnitPrice: leaseRent.Amount,
			Amount:    leaseRent.Amount,
			Kind:      "prepaid_rent",
		})
	}

	for _, code := range profile.FirstPayment.FeeCodes {
		amount, label := resolveFeeLine(code, catalog, leaseRent, locale)
		items = append(items, rentaldomain.LineItem{
			Code:      "fee:" + code,
			Label:     label,
			Quantity:  1,
			UnitPrice: amount,
			Amount:    amount,
			Kind:      "fee",
		})
	}

	return items
}

// resolveFeeLine resolves one fee code to (amount, label) against the
// catalog map. Falls back to the zero-amount / code-as-label stub when the
// code is absent from the catalog, the catalog lookup errored upstream (an
// empty map), or the entry's kind isn't resolved here (see
// FeeCatalogEntry.DefaultKind doc) — lease creation must never hard-fail on a
// fee-catalog gap.
func resolveFeeLine(code string, catalog map[string]FeeCatalogEntry, leaseRent domain.Money, locale string) (amount int64, label string) {
	entry, found := catalog[code]
	if !found {
		return 0, code
	}
	resolved, ok, err := resolveFeeAmount(entry, leaseRent)
	if err != nil || !ok {
		return 0, feeCatalogLabel(entry, locale)
	}
	return resolved, feeCatalogLabel(entry, locale)
}

// firstPaymentLineLabel returns the localized label for a built-in line code.
// Falls back to the code itself when the locale or key is missing. Kept tiny
// — the canonical strings live in the FE i18n files; the backend only needs
// enough to render a defensible receipt fallback when the FE isn't involved.
func firstPaymentLineLabel(code, locale string) string {
	if locale != "fr" {
		// English fallback
		switch code {
		case "security_deposit":
			return "Security deposit"
		}
		if len(code) > len("prepaid_rent_month_") && code[:len("prepaid_rent_month_")] == "prepaid_rent_month_" {
			return "Prepaid rent — month " + code[len("prepaid_rent_month_"):]
		}
		return code
	}
	switch code {
	case "security_deposit":
		return "Caution"
	}
	if len(code) > len("prepaid_rent_month_") && code[:len("prepaid_rent_month_")] == "prepaid_rent_month_" {
		return "Loyer payé d'avance — mois " + code[len("prepaid_rent_month_"):]
	}
	return code
}

// buildFees resolves each fee code against the catalog map for the snapshot's
// `fees` array (Phase 7 / wave-1e). A code absent from the catalog, or whose
// kind isn't resolved here, falls back to the pre-Phase-7 stub (label=code,
// amount="0") — see FeeCatalogEntry.DefaultKind and resolveFeeLine.
func buildFees(codes []string, catalog map[string]FeeCatalogEntry, leaseRent domain.Money, locale string) []FirstPaymentSnapshotFee {
	if len(codes) == 0 {
		return []FirstPaymentSnapshotFee{}
	}

	fees := make([]FirstPaymentSnapshotFee, 0, len(codes))
	for _, code := range codes {
		amount, label := resolveFeeLine(code, catalog, leaseRent, locale)
		fees = append(fees, FirstPaymentSnapshotFee{
			Code:          code,
			LabelResolved: label,
			Amount:        fmt.Sprintf("%d", amount),
			Kind:          "one_time",
		})
	}
	return fees
}
