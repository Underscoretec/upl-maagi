// PostgresCountryPackReader implements the CountryPackReader port (defined
// in fee_catalog_resolver.go) by reading the L1 country pack from
// tenant.regulatory_profiles via its repository.
//
// Lookup chain:
//  1. Read the tenant's country code from tenant.organizations.country.
//  2. Call RegulatoryProfileRepository.GetMostSpecificByCountry(country)
//     to retrieve the most-specific active pack for that country.
//  3. Unmarshal the pack's config.defaults JSONB into the typed defaults
//     shape and return the requested slice (fee catalog for now).
//
// PR-3 wires this up for the first time. The resolver itself was
// introduced in PR-2 with a NoOpCountryPackReader; this swaps in the
// real implementation in the bootstrap.
package resolvers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// regulatoryProfileReader is the narrow slice of
// shared/domain.RegulatoryProfileRepository the reader needs. Defining it
// locally lets the reader's tests substitute a fake without pulling in
// the full repository or its postgres dependency.
type regulatoryProfileReader interface {
	GetMostSpecificByCountry(ctx context.Context, country string) (*sharedDomain.RegulatoryProfile, error)
}

// tenantCountryReader is the narrow slice of TenantRepository the reader
// needs — just the country field. Returns "" + nil error when the tenant
// has no country set (rollout window pre-backfill).
type tenantCountryReader interface {
	GetCountry(ctx context.Context, tenantID sharedDomain.ID) (string, error)
}

// PostgresCountryPackReader implements CountryPackReader by composing the
// tenant + regulatory-profile repositories.
type PostgresCountryPackReader struct {
	tenants  tenantCountryReader
	profiles regulatoryProfileReader
}

// NewPostgresCountryPackReader constructs the reader. Both dependencies
// are required — a nil dependency is a programming error caught here so
// the failure is at bootstrap, not at first request.
func NewPostgresCountryPackReader(tenants tenantCountryReader, profiles regulatoryProfileReader) *PostgresCountryPackReader {
	if tenants == nil {
		panic("resolvers.NewPostgresCountryPackReader: tenants reader is required")
	}
	if profiles == nil {
		panic("resolvers.NewPostgresCountryPackReader: profiles reader is required")
	}
	return &PostgresCountryPackReader{tenants: tenants, profiles: profiles}
}

// packDefaultsForCountry looks up the most-specific active pack for a country
// code and unmarshals its config.defaults. Returns (nil, nil) — "no L1
// contribution" — when the code is empty, no active pack covers it, or the pack
// carries no defaults. Errors only on genuine I/O failures or malformed JSONB.
// This is the shared core behind both the by-tenant and the by-code readers.
func (r *PostgresCountryPackReader) packDefaultsForCountry(ctx context.Context, country string) (*packDefaults, error) {
	if country == "" {
		return nil, nil
	}
	pack, err := r.profiles.GetMostSpecificByCountry(ctx, country)
	if err != nil {
		if errors.Is(err, sharedDomain.ErrNotFound) {
			// No pack covers this country. The framework's design assumes every
			// supported country has a pack, but during rollout a country may be
			// set before its pack is seeded. Treat as "no L1 contribution".
			return nil, nil
		}
		return nil, fmt.Errorf("country_pack_reader: lookup pack for country %q: %w", country, err)
	}
	if pack == nil || len(pack.Config.Defaults) == 0 {
		return nil, nil
	}
	var defaults packDefaults
	if err := json.Unmarshal(pack.Config.Defaults, &defaults); err != nil {
		return nil, fmt.Errorf("country_pack_reader: unmarshal defaults for pack %q: %w", pack.ID, err)
	}
	return &defaults, nil
}

// GetFeeCatalogForCountry returns a country's L1 fee catalog BY CODE (no tenant
// / no RLS — reads the global config.country_profiles reference table). Returns
// (nil, nil) when no pack covers the code or it carries no fee_catalog. This is
// the by-code twin of GetFeeCatalogForTenant, used by the platform-admin
// country first-invoice simulator.
func (r *PostgresCountryPackReader) GetFeeCatalogForCountry(ctx context.Context, country string) ([]tenantDomain.CatalogFee, error) {
	defaults, err := r.packDefaultsForCountry(ctx, country)
	if err != nil || defaults == nil || len(defaults.FeeCatalog) == 0 {
		return nil, err
	}
	return defaults.FeeCatalog, nil
}

// GetPaymentProfileForCountry returns a country's L1 payment profile BY CODE (no
// tenant). Returns (nil, nil) when no pack covers the code or it carries no
// payment_profile. By-code twin of GetPaymentProfileForTenant.
func (r *PostgresCountryPackReader) GetPaymentProfileForCountry(ctx context.Context, country string) (*tenantDomain.PaymentProfileSnapshot, error) {
	defaults, err := r.packDefaultsForCountry(ctx, country)
	if err != nil || defaults == nil {
		return nil, err
	}
	return defaults.PaymentProfile, nil
}

// GetRenewalProfileForCountry returns a country's L1 renewal profile BY CODE
// (billing.renewal.* defaults). Returns (nil, nil) when no pack covers the code
// or it carries no renewal section.
func (r *PostgresCountryPackReader) GetRenewalProfileForCountry(ctx context.Context, country string) (*tenantDomain.RenewalProfileSnapshot, error) {
	defaults, err := r.packDefaultsForCountry(ctx, country)
	if err != nil || defaults == nil {
		return nil, err
	}
	return defaults.Renewal, nil
}

// GetRenewalProfileForTenant resolves the tenant's country then returns its L1
// renewal profile. (nil, nil) = "this layer contributes nothing".
func (r *PostgresCountryPackReader) GetRenewalProfileForTenant(ctx context.Context, tenantID sharedDomain.ID) (*tenantDomain.RenewalProfileSnapshot, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	return r.GetRenewalProfileForCountry(ctx, country)
}

// GetFeeCatalogForTenant satisfies CountryPackReader. Returns (nil, nil)
// — meaning "this layer contributes nothing" — when:
//   - the tenant has no country set yet (pre-backfill rollout window), OR
//   - no active regulatory profile covers the tenant's country, OR
//   - the pack's config.defaults does not carry a fee_catalog
//
// Returns an error only on genuine I/O failures or malformed JSONB.
func (r *PostgresCountryPackReader) GetFeeCatalogForTenant(ctx context.Context, tenantID sharedDomain.ID) ([]tenantDomain.CatalogFee, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	return r.GetFeeCatalogForCountry(ctx, country)
}

// GetPaymentProfileForTenant satisfies CountryPackReader. Returns
// (nil, nil) — "this layer contributes nothing" — when the tenant has
// no country, no active pack covers it, or the pack does not carry a
// payment_profile. Errors only on genuine I/O failures or malformed
// JSONB.
//
// Layered via the standard chain: tenants.GetCountry → by-code lookup.
func (r *PostgresCountryPackReader) GetPaymentProfileForTenant(ctx context.Context, tenantID sharedDomain.ID) (*tenantDomain.PaymentProfileSnapshot, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	return r.GetPaymentProfileForCountry(ctx, country)
}

// GetUISchemasForTenant satisfies CountryPackReader. Returns (nil, nil)
// — "this layer contributes nothing" — when the tenant has no country,
// no active pack covers it, or the pack does not carry ui_schemas.
// Errors only on genuine I/O failures or malformed JSONB.
//
// UI schemas live in the sibling top-level `ui_schemas` block of the
// pack's config JSONB, NOT inside `defaults` — matching the shape
// documented in 02-country-adaptive-forms.md. The unmarshal target is
// the shared customizations.UISchemaSet, keyed by schema name.
func (r *PostgresCountryPackReader) GetUISchemasForTenant(ctx context.Context, tenantID sharedDomain.ID) (customizations.UISchemaSet, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	if country == "" {
		return nil, nil
	}

	pack, err := r.profiles.GetMostSpecificByCountry(ctx, country)
	if err != nil {
		if errors.Is(err, sharedDomain.ErrNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("country_pack_reader: lookup pack for country %q: %w", country, err)
	}
	if pack == nil || len(pack.Config.UISchemas) == 0 {
		return nil, nil
	}

	var schemas customizations.UISchemaSet
	if err := json.Unmarshal(pack.Config.UISchemas, &schemas); err != nil {
		return nil, fmt.Errorf("country_pack_reader: unmarshal ui_schemas for pack %q: %w", pack.ID, err)
	}
	if len(schemas) == 0 {
		return nil, nil
	}
	return schemas, nil
}

// GetPaymentMethodsForTenant satisfies CountryPackReader. Returns (nil, nil)
// — "this layer contributes nothing" — when the tenant has no country, no
// active pack covers it, or the pack does not carry defaults.payment_methods.
// Errors only on genuine I/O failures or malformed JSONB. Same lookup chain
// as GetFeeCatalogForTenant; payment_methods lives alongside fee_catalog
// inside config.defaults (not the sibling ui_schemas block).
func (r *PostgresCountryPackReader) GetPaymentMethodsForTenant(ctx context.Context, tenantID sharedDomain.ID) (customizations.PaymentMethodSet, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	if country == "" {
		return nil, nil
	}

	pack, err := r.profiles.GetMostSpecificByCountry(ctx, country)
	if err != nil {
		if errors.Is(err, sharedDomain.ErrNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("country_pack_reader: lookup pack for country %q: %w", country, err)
	}
	if pack == nil || len(pack.Config.Defaults) == 0 {
		return nil, nil
	}

	var defaults packDefaults
	if err := json.Unmarshal(pack.Config.Defaults, &defaults); err != nil {
		return nil, fmt.Errorf("country_pack_reader: unmarshal defaults for pack %q: %w", pack.ID, err)
	}
	if len(defaults.PaymentMethods) == 0 {
		return nil, nil
	}
	return defaults.PaymentMethods, nil
}

// GetRenterDocumentCultureForTenant satisfies the narrow pack-reader port the
// RenterDocumentCultureResolver needs (Gap B —
// docs/proposals/agency/renter-statements-and-document-culture.md §2).
// Returns ("", nil) — "this layer contributes nothing" — when the tenant has
// no country, no active pack covers it, or the pack does not carry
// defaults.renter_document_culture. Errors only on genuine I/O failures or
// malformed JSONB. Same lookup chain as GetInvoiceTaxLineForTenant;
// renter_document_culture lives alongside the other scalar defaults inside
// config.defaults.
func (r *PostgresCountryPackReader) GetRenterDocumentCultureForTenant(ctx context.Context, tenantID sharedDomain.ID) (customizations.RenterDocumentCulture, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return "", fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	if country == "" {
		return "", nil
	}
	pack, err := r.profiles.GetMostSpecificByCountry(ctx, country)
	if err != nil {
		if errors.Is(err, sharedDomain.ErrNotFound) {
			return "", nil
		}
		return "", fmt.Errorf("country_pack_reader: lookup pack for country %q: %w", country, err)
	}
	if pack == nil || len(pack.Config.Defaults) == 0 {
		return "", nil
	}
	var defaults packDefaults
	if err := json.Unmarshal(pack.Config.Defaults, &defaults); err != nil {
		return "", fmt.Errorf("country_pack_reader: unmarshal defaults for pack %q: %w", pack.ID, err)
	}
	return defaults.RenterDocumentCulture, nil
}

// GetMoveInspectionTemplateForTenant returns the country pack's L1 contribution
// to the move-in/move-out inspection template (config.defaults.move_inspection_template),
// or an all-empty-section template + nil — "this layer contributes nothing" — when
// the tenant has no country, no active pack covers it, or the pack carries no
// template. Errors only on genuine I/O failures or malformed JSONB. Same lookup
// chain as the sibling pack-reader methods.
func (r *PostgresCountryPackReader) GetMoveInspectionTemplateForTenant(ctx context.Context, tenantID sharedDomain.ID) (customizations.MoveInspectionTemplate, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return customizations.MoveInspectionTemplate{}, fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	if country == "" {
		return customizations.MoveInspectionTemplate{}, nil
	}
	pack, err := r.profiles.GetMostSpecificByCountry(ctx, country)
	if err != nil {
		if errors.Is(err, sharedDomain.ErrNotFound) {
			return customizations.MoveInspectionTemplate{}, nil
		}
		return customizations.MoveInspectionTemplate{}, fmt.Errorf("country_pack_reader: lookup pack for country %q: %w", country, err)
	}
	if pack == nil || len(pack.Config.Defaults) == 0 {
		return customizations.MoveInspectionTemplate{}, nil
	}
	var defaults packDefaults
	if err := json.Unmarshal(pack.Config.Defaults, &defaults); err != nil {
		return customizations.MoveInspectionTemplate{}, fmt.Errorf("country_pack_reader: unmarshal defaults for pack %q: %w", pack.ID, err)
	}
	return defaults.MoveInspectionTemplate, nil
}

// GetChargeScheduleForTenant returns the country pack's L1 contribution to the
// move-out standard-charge schedule (config.defaults.charge_schedule), or (nil,
// nil) — "this layer contributes nothing" — when the tenant has no country, no
// pack covers it, or the pack carries no schedule. Errors only on I/O / malformed
// JSONB. Same lookup chain as the sibling pack-reader methods.
func (r *PostgresCountryPackReader) GetChargeScheduleForTenant(ctx context.Context, tenantID sharedDomain.ID) (customizations.ChargeSchedule, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	if country == "" {
		return nil, nil
	}
	pack, err := r.profiles.GetMostSpecificByCountry(ctx, country)
	if err != nil {
		if errors.Is(err, sharedDomain.ErrNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("country_pack_reader: lookup pack for country %q: %w", country, err)
	}
	if pack == nil || len(pack.Config.Defaults) == 0 {
		return nil, nil
	}
	var defaults packDefaults
	if err := json.Unmarshal(pack.Config.Defaults, &defaults); err != nil {
		return nil, fmt.Errorf("country_pack_reader: unmarshal defaults for pack %q: %w", pack.ID, err)
	}
	return defaults.ChargeSchedule, nil
}

// GetDefaultDialCodeForTenant satisfies the dial-code reader port used by
// DialCodeResolver. Returns ("", nil) — "no L1 contribution" — when the
// tenant has no country, no pack covers it, or the pack does not carry
// a top-level default_dial_code. Errors only on genuine I/O failures or
// malformed JSONB.
//
// The resolver treats the empty return as "no default; caller requires
// full E.164". See DialCodeResolver's package doc for why there's no
// platform floor.
// GetPhoneDefaultsForTenant returns the tenant's country (ISO 3166) and the
// countries its country pack lists first in the phone picker. Both are empty
// when unknown; errors only on genuine I/O failures or malformed JSONB.
func (r *PostgresCountryPackReader) GetPhoneDefaultsForTenant(ctx context.Context, tenantID sharedDomain.ID) (string, []string, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return "", nil, fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	if country == "" {
		return "", nil, nil
	}
	pack, err := r.profiles.GetMostSpecificByCountry(ctx, country)
	if err != nil {
		if errors.Is(err, sharedDomain.ErrNotFound) {
			return country, nil, nil
		}
		return country, nil, fmt.Errorf("country_pack_reader: lookup pack for country %q: %w", country, err)
	}
	if pack == nil || len(pack.Config.Defaults) == 0 {
		return country, nil, nil
	}
	var defaults packDefaults
	if err := json.Unmarshal(pack.Config.Defaults, &defaults); err != nil {
		return country, nil, fmt.Errorf("country_pack_reader: unmarshal defaults for pack %q: %w", pack.ID, err)
	}
	return country, defaults.PreferredPhoneCountries, nil
}

func (r *PostgresCountryPackReader) GetDefaultDialCodeForTenant(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return "", fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	if country == "" {
		return "", nil
	}

	pack, err := r.profiles.GetMostSpecificByCountry(ctx, country)
	if err != nil {
		if errors.Is(err, sharedDomain.ErrNotFound) {
			return "", nil
		}
		return "", fmt.Errorf("country_pack_reader: lookup pack for country %q: %w", country, err)
	}
	if pack == nil || len(pack.Config.Defaults) == 0 {
		return "", nil
	}

	var defaults packDefaults
	if err := json.Unmarshal(pack.Config.Defaults, &defaults); err != nil {
		return "", fmt.Errorf("country_pack_reader: unmarshal defaults for pack %q: %w", pack.ID, err)
	}
	return defaults.DefaultDialCode, nil
}

// GetDepositCustodyForTenant returns the country pack's default deposit holder
// for the tenant's country, or ("", nil) when there is no country, no pack, or
// the pack declares none (the L0 default then applies).
func (r *PostgresCountryPackReader) GetDepositCustodyForTenant(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return "", fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	defaults, err := r.packDefaultsForCountry(ctx, country)
	if err != nil || defaults == nil {
		return "", err
	}
	return defaults.DepositCustody, nil
}

// GetPartyTitlesForTenant returns the country pack's choice of naming people
// with their title, or nil when there is no country, no pack, or the pack
// declares none (the L0 default then applies).
func (r *PostgresCountryPackReader) GetPartyTitlesForTenant(ctx context.Context, tenantID sharedDomain.ID) (*bool, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	defaults, err := r.packDefaultsForCountry(ctx, country)
	if err != nil || defaults == nil {
		return nil, err
	}
	return defaults.PartyTitles, nil
}

// GetInvoiceTaxLineForTenant returns the country pack's invoice tax-line policy
// ("auto"|"hidden"|"always"), or ("", nil) when the tenant has no country, no
// pack covers it, or the pack declares no policy — in which case the resolver
// falls through to the L0 default ("auto"). Errors only on I/O / malformed JSONB.
func (r *PostgresCountryPackReader) GetInvoiceTaxLineForTenant(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return "", fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	if country == "" {
		return "", nil
	}
	pack, err := r.profiles.GetMostSpecificByCountry(ctx, country)
	if err != nil {
		if errors.Is(err, sharedDomain.ErrNotFound) {
			return "", nil
		}
		return "", fmt.Errorf("country_pack_reader: lookup pack for country %q: %w", country, err)
	}
	if pack == nil || len(pack.Config.Defaults) == 0 {
		return "", nil
	}
	var defaults packDefaults
	if err := json.Unmarshal(pack.Config.Defaults, &defaults); err != nil {
		return "", fmt.Errorf("country_pack_reader: unmarshal defaults for pack %q: %w", pack.ID, err)
	}
	return defaults.InvoiceTaxLine, nil
}

// GetDefaultCurrencyForTenant satisfies the currency reader port used by
// CurrencyResolver. Returns ("", nil) — meaning "this layer contributes
// nothing" — when the tenant has no country, no pack covers it, or the
// pack does not carry a top-level currency. Errors only on genuine I/O
// failures or malformed JSONB.
//
// The resolver treats the empty return as "fall through to
// PlatformDefaultCurrency (XOF)" — matching how the other reader methods
// signal "no L1 contribution" via nil.
func (r *PostgresCountryPackReader) GetDefaultCurrencyForTenant(ctx context.Context, tenantID sharedDomain.ID) (string, error) {
	country, err := r.tenants.GetCountry(ctx, tenantID)
	if err != nil {
		return "", fmt.Errorf("country_pack_reader: read tenant country: %w", err)
	}
	if country == "" {
		return "", nil
	}

	pack, err := r.profiles.GetMostSpecificByCountry(ctx, country)
	if err != nil {
		if errors.Is(err, sharedDomain.ErrNotFound) {
			return "", nil
		}
		return "", fmt.Errorf("country_pack_reader: lookup pack for country %q: %w", country, err)
	}
	if pack == nil || len(pack.Config.Defaults) == 0 {
		return "", nil
	}

	var defaults packDefaults
	if err := json.Unmarshal(pack.Config.Defaults, &defaults); err != nil {
		return "", fmt.Errorf("country_pack_reader: unmarshal defaults for pack %q: %w", pack.ID, err)
	}
	return defaults.Currency, nil
}

// packDefaults mirrors the documented schema for
// RegulatoryProfile.Config.Defaults (proposal §"Country packs — the new
// lever"). PR-3 consumed FeeCatalog; PR-4 added PaymentProfile; this PR
// adds Currency. Subsequent PRs add the other fields (timezone,
// primary_language, etc.).
//
// Kept local to this package so the shared domain stays type-free of
// module specifics — see RegulatoryProfileConfig.Defaults (json.RawMessage).
type packDefaults struct {
	FeeCatalog     []tenantDomain.CatalogFee            `json:"fee_catalog,omitempty"`
	PaymentProfile *tenantDomain.PaymentProfileSnapshot `json:"payment_profile,omitempty"`

	// Renewal is the country pack's L1 contribution to the renewal knobs
	// (billing.renewal.*) — e.g. the regulatory renewal fee selection. Consumed
	// by the renewal preview + effective read, merged under the L2 tenant override.
	Renewal *tenantDomain.RenewalProfileSnapshot `json:"renewal,omitempty"`

	// Currency is the ISO 4217 currency code the country pack declares
	// as the default for tenants in this country (e.g. "XOF" for CI,
	// "EUR" for FR). Consumers who need currency (invoice module,
	// property analytics, etc.) go through CurrencyResolver rather than
	// reading this field directly.
	Currency string `json:"currency,omitempty"`

	// InvoiceTaxLine is the country pack's tax-line policy for invoices/avis:
	// "auto" (show only when tax ≠ 0), "hidden" (never — e.g. CI), "always".
	// Consumed via TaxLinePolicyResolver. Empty means "no L1 contribution"
	// (falls back to the L0 default "auto").
	InvoiceTaxLine string `json:"invoice_tax_line,omitempty"`

	// DepositCustody is the country's default holder of a new lease's security
	// deposit ("held_by_agency" | "held_by_owner"; knob
	// leasing.deposit_custody_default). Empty means "no L1 contribution".
	DepositCustody string `json:"deposit_custody,omitempty"`

	// PartyTitles is whether the country names people with their title (knob
	// localization.party_titles). Nil means "no L1 contribution".
	PartyTitles *bool `json:"party_titles,omitempty"`

	// DefaultDialCode is the E.164 dial code the country pack declares
	// as the default for bare-number normalization (e.g. "+225" for CI,
	// "+33" for FR). Consumers go through DialCodeResolver. Empty means
	// "no default; require full E.164 from the user".
	DefaultDialCode string `json:"default_dial_code,omitempty"`

	// PreferredPhoneCountries are the ISO 3166 codes listed first in the phone
	// country picker (knob localization.preferred_phone_countries). Empty means
	// "no L1 contribution".
	PreferredPhoneCountries []string `json:"preferred_phone_countries,omitempty"`

	// PaymentMethods is the country pack's L1 contribution to the payment-
	// method catalog (Payment Method Catalog Phase 2, Stage B). Consumed via
	// financialServices.PaymentMethodCatalog.ListForTenant, merged on top of
	// the L0 platform default (embedded YAML) and under the L2 tenant
	// override (TenantSettings.PaymentMethodCatalog). Empty means "no L1
	// contribution".
	PaymentMethods customizations.PaymentMethodSet `json:"payment_methods,omitempty"`

	// RenterDocumentCulture is the country pack's L1 contribution to the
	// renter document-culture knob (Gap B — notice_first | invoice_first).
	// Consumed via RenterDocumentCultureResolver, merged on top of the L0
	// platform default (DefaultRenterDocumentCulture) and under the L2
	// tenant override (TenantSettings.RenterDocumentCulture). Empty means
	// "no L1 contribution" (falls through to L0).
	RenterDocumentCulture customizations.RenterDocumentCulture `json:"renter_document_culture,omitempty"`

	// MoveInspectionTemplate is the country pack's L1 contribution to the
	// move-in/move-out inspection template — provider-specific meters (e.g.
	// CIE / SODECI for Côte d'Ivoire), a localized condition scale, or a
	// market-specific room/item checklist. Consumed via
	// MoveInspectionTemplateResolver, merged by section on top of the L0
	// platform default (DefaultInspectionTemplate) and under the L2 tenant
	// override (TenantSettings.MoveInspectionTemplate). An all-empty-section
	// value means "no L1 contribution".
	MoveInspectionTemplate customizations.MoveInspectionTemplate `json:"move_inspection_template,omitempty"`

	// ChargeSchedule is the country pack's L1 contribution to the move-out
	// standard-charge schedule (barème) — key/badge replacement, standard
	// cleaning, etc. Consumed via ChargeScheduleResolver, merged by code on top
	// of the L0 default (empty) and under the L2 tenant override
	// (TenantSettings.ChargeSchedule). Empty means "no L1 contribution".
	ChargeSchedule customizations.ChargeSchedule `json:"charge_schedule,omitempty"`
}
