// fee_catalog_reader.go — Wave 1E / Phase 7 (lease-activation-flow design §9).
//
// Completes the fee-resolution stub flagged throughout lease_settings_resolver.go
// (buildFeeStubs / TODO(wave-1c|1e)): BuildFirstPaymentLineItems and
// BuildFirstPaymentSnapshot now resolve each FirstPayment.FeeCodes entry against
// the tenant's effective fee catalog instead of emitting a zero-amount
// placeholder.
//
// FeeCatalogReader is a narrow port (not a direct import of the tenant module —
// rental must not depend on tenant's domain/resolvers packages) satisfied by a
// bootstrap adapter wrapping tenantResolvers.FeeCatalogResolver.Resolve. This
// mirrors the sibling port financial already wires for the First Invoice
// composition (cmd/api/bootstrap/modules/first_invoice_wiring.go's
// feeCatalogReader) — same shape, different module.
package services

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/feecalc"
)

// FeeCatalogEntry is the narrow fee-catalog shape fee resolution needs. Mirrors
// the relevant subset of tenantDomain.CatalogFee (code, translations, amount,
// currency, kind) — rental stays free of a tenant import; the bootstrap adapter
// does the field mapping.
type FeeCatalogEntry struct {
	// Code is the stable machine identifier referenced by
	// FirstPaymentConfig.FeeCodes (e.g. "agency_fee").
	Code string
	// Translations maps locale ("en"/"fr") to a human-readable label.
	Translations map[string]string
	// DefaultAmount is a decimal string: for DefaultKind="fixed" a minor-unit
	// amount (e.g. "50000"); for DefaultKind="percent_of_monthly_rent" a
	// basis-points value (e.g. "10000" = 100%). Mirrors
	// tenantDomain.CatalogFee.DefaultAmount exactly.
	DefaultAmount string
	// Currency is the ISO 4217 currency code the fee's amount is denominated
	// in. Not currently cross-checked against the lease's currency — resolved
	// fees are assumed tenant-wide single-currency (matches lease creation's
	// existing assumption that MonthlyRent/SecurityDeposit share one currency).
	Currency string
	// DefaultKind is the calculation kind. Only "fixed" and
	// "percent_of_monthly_rent" are resolved here (per lease-activation-flow
	// design §8.2/§9); any other kind (percent_of_base, fixed_per_unit,
	// operator_input) falls back to the pre-existing zero-amount stub — those
	// compositions are the financial module's First Invoice generator's
	// concern (ComposeFees), not the schedule-mode first-payment row.
	DefaultKind string
}

// FeeCatalogReader resolves a tenant's effective (platform → country-pack →
// tenant-override) fee catalog. Satisfied by a bootstrap adapter over
// tenantResolvers.FeeCatalogResolver.Resolve. Optional on LeaseService (nil =
// fee codes fall back to the stub placeholder, preserving pre-Phase-7
// behaviour).
type FeeCatalogReader interface {
	Resolve(ctx context.Context, tenantID domain.ID) ([]FeeCatalogEntry, error)
}

// resolveFeeCatalogMap resolves the tenant's fee catalog into a code-keyed map
// for O(1) lookup while building first-payment line items. Returns an empty
// (non-nil) map on any error or when reader/codes are absent — callers treat a
// missing entry as "fall back to the stub", never as a hard failure, so a
// catalog read error must not block lease creation.
func resolveFeeCatalogMap(ctx context.Context, reader FeeCatalogReader, tenantID domain.ID, feeCodes []string) map[string]FeeCatalogEntry {
	out := map[string]FeeCatalogEntry{}
	if reader == nil || len(feeCodes) == 0 {
		return out
	}
	entries, err := reader.Resolve(ctx, tenantID)
	if err != nil {
		return out
	}
	for _, e := range entries {
		out[e.Code] = e
	}
	return out
}

// resolveFeeAmount computes the resolved minor-unit amount for a catalog
// entry, given the lease's monthly rent (needed for percent_of_monthly_rent).
// Reuses the shared feecalc engine so the percent math matches the financial
// module's First Invoice fee composition exactly (no duplicated rounding
// rule). ok=false means "this kind isn't resolved here" — the caller falls
// back to the stub.
func resolveFeeAmount(entry FeeCatalogEntry, monthlyRent domain.Money) (amount int64, ok bool, err error) {
	raw, err := parseDecimalToMinorUnits(entry.DefaultAmount)
	if err != nil {
		return 0, false, fmt.Errorf("fee %q: %w", entry.Code, err)
	}

	switch entry.DefaultKind {
	case "fixed":
		return raw, true, nil
	case "percent_of_monthly_rent":
		money, calcErr := feecalc.Calculate(feecalc.Input{
			Kind:        feecalc.KindPercentOfMonthlyRent,
			Currency:    monthlyRent.Currency,
			RateBP:      int(raw),
			MonthlyRent: monthlyRent.Amount,
		})
		if calcErr != nil {
			return 0, false, fmt.Errorf("fee %q: %w", entry.Code, calcErr)
		}
		return money.Amount, true, nil
	default:
		// percent_of_base / fixed_per_unit / operator_input — not resolved for
		// the schedule-mode first-payment row (see FeeCatalogEntry.DefaultKind
		// doc). Caller falls back to the stub placeholder.
		return 0, false, nil
	}
}

// feeCatalogLabel resolves the locale-aware label for a catalog entry, falling
// back fr→en→code, matching financial/application/services.feeLabel's
// fallback order (kept as a small intentional duplicate — the two live in
// different modules that must not import each other for one 10-line helper).
func feeCatalogLabel(entry FeeCatalogEntry, locale string) string {
	if locale != "" {
		if v, ok := entry.Translations[locale]; ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	for _, l := range []string{"fr", "en"} {
		if v, ok := entry.Translations[l]; ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	return entry.Code
}

// parseDecimalToMinorUnits parses a decimal amount string (as stored in
// CatalogFee.DefaultAmount) into int64 minor units / basis points. Accepts
// plain integers and trailing-zero decimals ("50000.00"); truncates any
// fractional minor unit. Intentionally mirrors
// financial/application/services.parseMinorUnits — both are tiny (<15 line)
// helpers kept local to their module rather than factored into a shared
// package, to avoid a cross-module import for one parse function.
func parseDecimalToMinorUnits(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	if v, err := strconv.ParseInt(s, 10, 64); err == nil {
		return v, nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q", s)
	}
	return int64(f), nil
}
