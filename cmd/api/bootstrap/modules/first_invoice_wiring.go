package modules

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/cmd/api/bootstrap"
	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialEvents "maagi/internal/modules/financial/infrastructure/events"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	tenantResolvers "maagi/internal/modules/tenant/application/resolvers"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedConfig "maagi/internal/shared/config"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// feeCatalogReader is the narrow slice of the tenant fee-catalog resolver the
// composition adapter needs (G5): the L0→L1→L2 merged catalog for a tenant.
type feeCatalogReader interface {
	Resolve(ctx context.Context, tenantID sharedDomain.ID) ([]tenantDomain.CatalogFee, error)
	// ResolveWithProvenance additionally returns, per fee code, the layer that
	// defined it (platform|country|tenant) — so the simulator can tag each fee
	// rule with its provenance, matching GET /config/effective.
	ResolveWithProvenance(ctx context.Context, tenantID sharedDomain.ID) ([]tenantDomain.CatalogFee, map[string]customizations.Layer, error)
}

// paymentProfileReader is the narrow slice of tenantResolvers.CountryPackReader
// leaseCompositionAdapter needs (IF-12): just the L1 country-pack payment
// profile lookup. Declared locally (mirrors the same narrowing pattern used by
// PostgresCountryPackReader's own dependencies) so this file's tests can
// substitute a one-method fake without implementing the full
// CountryPackReader interface (fee catalog + UI schemas), and so this package
// doesn't need to import the resolvers package just for the interface type.
type paymentProfileReader interface {
	GetPaymentProfileForTenant(ctx context.Context, tenantID sharedDomain.ID) (*tenantDomain.PaymentProfileSnapshot, error)
}

// renewalPackReader is the narrow slice of the country-pack reader that provides the L1 renewal defaults
// (billing.renewal.*). Satisfied by *tenantResolvers.PostgresCountryPackReader; nil-safe.
type renewalPackReader interface {
	GetRenewalProfileForTenant(ctx context.Context, tenantID sharedDomain.ID) (*tenantDomain.RenewalProfileSnapshot, error)
}

// countryPackByCodeReader is the narrow BY-CODE slice of the country-pack reader
// the platform-admin country first-invoice simulator needs — payment profile +
// fee catalog for a country code, with no tenant (no RLS; reads the global
// config.country_profiles reference table). Declared locally so this file's tests
// substitute a one-method fake. Satisfied by *tenantResolvers.PostgresCountryPackReader.
type countryPackByCodeReader interface {
	GetPaymentProfileForCountry(ctx context.Context, country string) (*tenantDomain.PaymentProfileSnapshot, error)
	GetFeeCatalogForCountry(ctx context.Context, country string) ([]tenantDomain.CatalogFee, error)
}

// Note: the L2 tenant lease_defaults reader port is the package-level
// leaseDefaultsReader declared in recurring_invoice_wiring.go (same package) —
// the adapter's tenantDefaults field reuses it (G5).

// propertyOwnerReader is the narrow slice of propertyDomain.PropertyRepository
// leaseCompositionAdapter needs (IF-13): resolving a lease's property so its
// OwnerID can be passed to the renter_account ensure-step. Declared locally so
// tests substitute a one-method fake instead of implementing the full
// (much larger) PropertyRepository interface.
type propertyOwnerReader interface {
	FindByID(ctx context.Context, id sharedDomain.ID) (*propertyDomain.Property, error)
}

// renterClientCodeResolver implements financialServices.ClientCodeResolver by
// looking up a renter's code from the invoice/statement ClientID, which is the
// renter PROFILE id (rental.renters.id) for rental invoices. Non-renter clients
// resolve to "" — the numberer then uses its stable id-derived fallback so
// entity-aware templates never render an empty segment.
type renterClientCodeResolver struct {
	renters rentalDomain.RenterProfileRepository
}

func (r renterClientCodeResolver) ResolveClientCode(ctx context.Context, tenantID, clientID sharedDomain.ID) (string, error) {
	rp, err := r.renters.GetByIDWithTenant(ctx, clientID, tenantID)
	if err != nil || rp == nil || rp.RenterCode == nil {
		return "", nil
	}
	return *rp.RenterCode, nil
}

// ---- adapters (bootstrap glue for the go-forward First Invoice generator) ----

// pgxTransactor runs a unit of work on the RLS-fenced pgx pool, ENLISTING in an
// ambient pgx tx when one is already on the context and OPENING a fresh tenant tx
// otherwise (database.InTenantTx's enlist-or-open). This matters for the two ways
// financial settlements are driven:
//   - inside a background import tx (BackgroundRLSRunner): enlist, so the payment +
//     correlation commit atomically with the rest of the import row — the behaviour
//     the former gormTransactor gave via the request/background tx.
//   - standalone over HTTP: open a new tenant tx; tenant + role come from ctx,
//     which the tenant-context middleware seeds.
//
// Either way the tx is stashed in ctx so ctx-aware repos enlist in this one unit
// of work. This is the Transactor every financial flow now uses.
type pgxTransactor struct{ pool *pgxpool.Pool }

func (t pgxTransactor) RunInTransaction(ctx context.Context, fn func(context.Context) error) error {
	return database.InTenantTx(ctx, t.pool, database.TenantFromContext(ctx), database.UserRoleFromContext(ctx),
		func(txCtx context.Context, _ pgx.Tx) error {
			return fn(txCtx)
		})
}

// rlsRunner implements financialServices.TenantScopedRunner over the pgx
// RunInTenantTx (SET LOCAL ROLE app_user + tenant GUC) so an event-handler flow
// queries under the tenant's RLS context on the pilot pool. The closure ignores
// the explicit tx — ctx-aware pgx repos enlist in the ambient tx via ctx. This is
// the pgx twin of the former RunInBackgroundRLSContext(app.DB, …) path (the same
// conversion applied to the financial event handlers in #1131).
type rlsRunner struct{ pool *pgxpool.Pool }

func (r rlsRunner) RunInTenant(ctx context.Context, tenantID sharedDomain.ID, fn func(context.Context) error) error {
	// Inject the tenant into the Go context too (not just the DB session GUC), so
	// nested ctx-scoped reads that resolve their tenant via
	// database.TenantFromContext (e.g. the planner's ListRecurringInvoicePeriodStarts)
	// run scoped instead of erroring "unscoped" and being silently skipped — which
	// made the recurring sweeper / reconcile backfill issue nothing.
	ctx = database.ContextWithTenant(ctx, tenantID.String())
	return database.RunInTenantTx(ctx, r.pool, tenantID.String(), database.RoleAppUser, func(rlsCtx context.Context, _ pgx.Tx) error {
		return fn(rlsCtx)
	})
}

// firstInvoiceDraftGeneratorAdapter bridges the rental
// rentalInterfaces.FirstInvoiceDraftGenerator port (Phase 2 — prospect-to-
// renter migration) to financial's *FirstInvoiceOnActivation.OnLeaseCreated,
// so the rental module stays free of a financial import. Mirrors the
// LeaseAgreementGenerator adapter pattern (documents module).
type firstInvoiceDraftGeneratorAdapter struct {
	onActivation *financialServices.FirstInvoiceOnActivation
}

func (a firstInvoiceDraftGeneratorAdapter) GenerateFirstInvoiceDraft(ctx context.Context, tenantID, leaseID, generatedBy sharedDomain.ID) error {
	return a.onActivation.OnLeaseCreated(ctx, leaseID, tenantID, generatedBy)
}

// leaseCompositionAdapter implements financialServices.LeaseCompositionResolver.
// It reads the lease + renter (rental) and resolves the first-payment profile.
// G1 (minimal): produces deposit + prepaid rent from the resolved months; the
// catalog-driven fee composition (agency/registration/etc.) is G5. Runs inside
// the tenant RLS context (the runner set it).
type leaseCompositionAdapter struct {
	leases   rentalDomain.LeaseRepository
	renters  rentalDomain.RenterProfileRepository
	settings *rentalServices.LeaseSettingsResolver
	country  financialServices.TenantCountryReader

	// countryPack resolves the L1 country-pack payment profile (IF-12).
	// Optional (nil-safe): a nil reader, or a lookup that errors/returns
	// nothing, falls through to platform default + lease override only —
	// identical to pre-IF-12 behaviour.
	countryPack paymentProfileReader

	// countryByCode resolves a country's L0→L1 payment profile + fee catalog BY
	// CODE (no tenant) for the platform-admin first-invoice simulator. Optional
	// (nil-safe): nil → the simulator composes from the L0 platform defaults only.
	countryByCode countryPackByCodeReader

	// tenantDefaults resolves the L2 tenant lease_defaults payment profile (G5).
	// Optional (nil-safe): a nil reader, or a lookup that errors/returns no
	// payment profile, contributes no L2 override — the resolver then yields
	// L0 → L1 → L3 exactly as before this was wired.
	tenantDefaults leaseDefaultsReader

	// properties resolves the lease's property (for OwnerID) so IF-13's
	// renter_account ensure-step has what it needs. Optional (nil-safe): a
	// nil repo, or a lookup failure, just leaves OwnerID empty — the
	// ensure-step then skips account creation (and this activation) non-
	// fatally rather than guessing an owner.
	properties propertyOwnerReader

	// feeCatalog resolves the tenant's merged fee catalog for G5 fee
	// composition. Optional (nil-safe): nil / an error yields no fee lines
	// (deposit + prepaid only — pre-G5 behaviour).
	feeCatalog feeCatalogReader

	// configSnap reads the tenant's L2 config override snapshot — used by the
	// renewal preview to resolve billing.renewal.* (L0 registry default → L2
	// override). Optional (nil-safe): nil resolves renewal knobs at L0.
	configSnap configSnapshotReader

	// renewalPack resolves the L1 country-pack renewal defaults (billing.renewal.*),
	// inserted between L2 (tenant) and L0 (registry). Optional (nil-safe): nil → no L1.
	renewalPack renewalPackReader

	// entityConfig reads the centralized L3 (entity) override store (C2). The
	// lease's payment-profile L3 override is resolved from here, falling back to
	// the legacy lease.Settings until the C2.3 backfill (dual-read). Optional
	// (nil-safe): nil → legacy lease.Settings only.
	entityConfig customizations.EntityConfigReader
}

// leaseL3Override resolves a lease's L3 payment-profile override (C2.8 dual-read).
//
// lease.Settings is PREFERRED, with the entity store as the fallback. Rationale: for the PAYMENT PROFILE,
// lease.Settings is still the authoritative, always-current source — it is written by lease_crud on every
// lease create/edit and read by 5 consumers (payment matcher, schedule bootstrapper, status eval, lease
// service, this adapter). The entity store is a backfilled mirror (C2.3) + the forward write target; a
// lease edit after the backfill updates lease.Settings but not the store, so reading the store first would
// shadow the edit with a stale value (a real first-invoice billing risk). Reading lease.Settings first
// removes that. The store fallback serves leases that carry ONLY a store override (no lease.Settings) —
// e.g. a future API-only lease. (Renewal keys are independent: resolveRenewal* read the entity map
// directly, so renewal API overrides apply regardless of this order.)
//
// The full retirement — migrate all 5 consumers to the store, make lease_crud write the store, drop
// lease.Settings + the column — is tracked as C3 (too broad + billing-hot-path for C2). Nil-safe.
func (a *leaseCompositionAdapter) leaseL3Override(ctx context.Context, tenantID, leaseID sharedDomain.ID, lease *rentalDomain.Lease) *rentalDomain.PaymentProfile {
	if lease != nil && lease.Settings != nil && lease.Settings.PaymentProfile != nil {
		return lease.Settings.PaymentProfile
	}
	if a.entityConfig != nil && !leaseID.IsZero() {
		if o, err := a.entityConfig.GetEntityOverrides(ctx, customizations.EntityRef{
			TenantID: tenantID, Type: customizations.EntityKindLease, ID: leaseID,
		}); err == nil {
			if p := rentalDomain.EntityOverridesToPaymentProfile(o); p != nil {
				return p
			}
		}
	}
	return nil
}

// configSnapshotReader is the narrow slice of the tenant repository the renewal
// preview needs: the raw L2 override snapshot, so billing.renewal.* resolve L0→L2.
type configSnapshotReader interface {
	GetConfigLayerSnapshot(ctx context.Context, tenantID sharedDomain.ID) (tenantDomain.ConfigLayerSnapshot, error)
}

// PreviewFirstInvoice resolves the effective payment profile + fee catalog and composes a read-only
// first-invoice simulation — with per-field profile provenance AND per-fee layer provenance (CFG A1c.2).
// A zero leaseID is "sample mode" (L0→L2 for the given rent/lease_type). A non-zero leaseID is "lease
// mode": the lease's own override (L3) is applied and its real rent/type used. When rentMinor <= 0 (and
// no lease) it returns the rent-free "rules only" view. Implements financialServices.FirstInvoicePreviewer.
func (a *leaseCompositionAdapter) PreviewFirstInvoice(
	ctx context.Context,
	tenantID, leaseID sharedDomain.ID,
	rentMinor int64,
	currency, leaseType, compositionChoice string,
) (*financialServices.FirstInvoicePreview, error) {
	l1, l2, l3, leaseRent, leaseCurrency, leaseTypeFromLease, isLease, previewLease, err := a.resolvePreviewLayers(ctx, tenantID, leaseID)
	if err != nil {
		return nil, err
	}
	if isLease {
		rentMinor, currency, leaseType = leaseRent, leaseCurrency, leaseTypeFromLease
		// The lease's own regulatory track, exactly as the real first invoice composes it — otherwise
		// track-gated fees (CI fixed registration / legalization) would differ from the invoice.
		compositionChoice = previewLease.FirstPaymentCompositionChoice
	}
	profile := a.settings.Resolve(rentalDomain.DefaultPaymentProfile(), l1, l2, l3)

	in := financialServices.PreviewProfileInput{
		Basis:         string(profile.Basis),
		Frequency:     string(profile.Frequency),
		DueDay:        profile.DueDay,
		DayOverflow:   string(profile.DueDayOverflow),
		GraceDays:     profile.GraceDays,
		LeadTimeDays:  profile.LeadTimeDays,
		DepositMonths: profile.FirstPayment.DepositMonths,
		PrepaidMonths: profile.FirstPayment.EffectivePrepaidRentMonths(profile.Frequency),
		FeeCodes:      profile.FirstPayment.FeeCodes,
		Provenance:    previewProfileProvenance(l1, l2, l3),
	}

	// Sample mode defaults the term to one year so term-based fees (registration) aren't computed at 1
	// month; lease mode would carry the lease's real term (not surfaced here yet).
	if !isLease {
		in.LeaseMonths = 12
	}

	// Sample mode may carry an UNSAVED editor override (live preview of changes before Save). Lease mode
	// is driven by the lease's own saved values, so the override is intentionally ignored there.
	if !isLease {
		if ov := financialServices.FirstInvoiceOverrideFrom(ctx); ov != nil {
			if ov.DepositMonths != nil {
				in.DepositMonths = *ov.DepositMonths
			}
			if ov.PrepaidMonths != nil {
				in.PrepaidMonths = *ov.PrepaidMonths
			}
			if ov.FeeCodes != nil {
				in.FeeCodes = *ov.FeeCodes
			}
			if ov.LeaseMonths != nil && *ov.LeaseMonths > 0 {
				in.LeaseMonths = *ov.LeaseMonths
			}
			in.QuantityByCode = ov.QuantityByCode
			in.AmountByCode = ov.AmountByCode
			in.CustomLines = ov.CustomLines
		}
	} else {
		// Lease mode: the lease's real term and its own saved per-lease inputs.
		leaseInputs := leaseFirstPaymentInputs(previewLease)
		in.LeaseMonths = leaseTermMonths(previewLease.StartDate, previewLease.EndDate)
		in.QuantityByCode = leaseInputs.FeeQuantities
		in.AmountByCode = leaseInputs.FeeAmounts
		in.CustomLines = leaseCustomFirstPaymentLines(previewLease)
	}

	fees := a.resolvePreviewFees(ctx, tenantID)
	in.LineOrder = a.resolveLineOrder(ctx, tenantID)

	// Rent-free "rules only" view when no sample rent is supplied (sample mode only).
	var out *financialServices.FirstInvoicePreview
	if rentMinor <= 0 {
		out = financialServices.ComposeFirstInvoiceRules(in, fees, currency, leaseType, compositionChoice)
	} else {
		out, err = financialServices.ComposeFirstInvoicePreview(in, fees, rentMinor, currency, leaseType, compositionChoice, "")
		if err != nil {
			return nil, err
		}
	}
	stampLeaseScope(out, leaseID, isLease)
	return out, nil
}

// stampLeaseScope marks a preview as lease-scoped (L0→L3) vs. sample (L0→L2).
func stampLeaseScope(p *financialServices.FirstInvoicePreview, leaseID sharedDomain.ID, isLease bool) {
	if p == nil || !isLease {
		return
	}
	p.Scope = "lease"
	p.LeaseID = leaseID.String()
}

// resolvePreviewFees resolves the tenant's merged fee catalog (L0→L2) with per-fee layer provenance and
// maps it to the preview's PreviewFee shape. Shared by the first-invoice and renewal previews. Nil-safe:
// a nil catalog reader or a read error yields no fees.
func (a *leaseCompositionAdapter) resolvePreviewFees(ctx context.Context, tenantID sharedDomain.ID) []financialServices.PreviewFee {
	if a.feeCatalog == nil {
		return nil
	}
	catalog, provenance, err := a.feeCatalog.ResolveWithProvenance(ctx, tenantID)
	if err != nil {
		return nil
	}
	fees := make([]financialServices.PreviewFee, 0, len(catalog))
	for _, cf := range catalog {
		level := string(customizations.LayerPlatform)
		if l, ok := provenance[cf.Code]; ok {
			level = string(l)
		}
		fees = append(fees, financialServices.PreviewFee{
			CatalogFeeInput: financialServices.CatalogFeeInput{
				Code: cf.Code, DefaultKind: cf.DefaultKind, DefaultAmount: cf.DefaultAmount,
				Currency: cf.Currency, Base: cf.Base, DefaultQuantity: cf.DefaultQuantity,
				CommissionEligible: cf.CommissionEligible, Taxable: cf.Taxable, Refundable: cf.Refundable,
				DisplayOrder: cf.DisplayOrder, Translations: cf.Translations, AppliesWhen: cf.AppliesWhen,
			},
			Level: level, // CFG A1c.2 — per-fee layer provenance
		})
	}
	return fees
}

// PreviewCountryFirstInvoice composes a first-invoice simulation from a COUNTRY's L0→L1 effective config
// (platform defaults + the country pack, no tenant / L2 / L3). It reuses the identical pure composition
// engine as PreviewFirstInvoice; provenance collapses to platform|country (previewProfileProvenance with
// nil L2/L3). When rentMinor <= 0 it returns the rent-free "rules only" view. Nil-safe: a nil countryByCode
// reader (or a country with no pack) composes from the L0 platform defaults only.
// Implements financialServices.CountryFirstInvoicePreviewer.
func (a *leaseCompositionAdapter) PreviewCountryFirstInvoice(
	ctx context.Context,
	country string,
	rentMinor int64,
	currency, leaseType, compositionChoice string,
) (*financialServices.FirstInvoicePreview, error) {
	var l1 *rentalDomain.PaymentProfile
	if a.countryByCode != nil {
		if snap, err := a.countryByCode.GetPaymentProfileForCountry(ctx, country); err == nil && snap != nil {
			p := rentalServices.SnapshotToPaymentProfile(*snap)
			l1 = &p
		}
	}
	profile := a.settings.Resolve(rentalDomain.DefaultPaymentProfile(), l1, nil, nil)

	in := financialServices.PreviewProfileInput{
		Basis:         string(profile.Basis),
		Frequency:     string(profile.Frequency),
		DueDay:        profile.DueDay,
		DayOverflow:   string(profile.DueDayOverflow),
		GraceDays:     profile.GraceDays,
		LeadTimeDays:  profile.LeadTimeDays,
		DepositMonths: profile.FirstPayment.DepositMonths,
		PrepaidMonths: profile.FirstPayment.EffectivePrepaidRentMonths(profile.Frequency),
		FeeCodes:      profile.FirstPayment.FeeCodes,
		Provenance:    previewProfileProvenance(l1, nil, nil),
	}

	fees := a.resolveCountryPreviewFees(ctx, country)

	var out *financialServices.FirstInvoicePreview
	var err error
	if rentMinor <= 0 {
		out = financialServices.ComposeFirstInvoiceRules(in, fees, currency, leaseType, compositionChoice)
	} else {
		out, err = financialServices.ComposeFirstInvoicePreview(in, fees, rentMinor, currency, leaseType, compositionChoice, "")
		if err != nil {
			return nil, err
		}
	}
	if out != nil {
		out.Scope = "country"
	}
	return out, nil
}

// resolveCountryPreviewFees merges the L0 default fee catalog with a country's L1 fees (by code) and maps
// them to PreviewFee, tagging each code country (when the pack defines it) or platform. Mirrors
// resolvePreviewFees but for the tenant-less country simulator. Nil-safe: a nil reader / read error yields
// the L0 defaults only.
func (a *leaseCompositionAdapter) resolveCountryPreviewFees(ctx context.Context, country string) []financialServices.PreviewFee {
	var l1Fees []tenantDomain.CatalogFee
	if a.countryByCode != nil {
		if f, err := a.countryByCode.GetFeeCatalogForCountry(ctx, country); err == nil {
			l1Fees = f
		}
	}
	countrySet := make(map[string]bool, len(l1Fees))
	for _, cf := range l1Fees {
		countrySet[cf.Code] = true
	}
	merged := tenantResolvers.MergeFeeCatalogByCode(tenantDomain.DefaultFeeCatalog(), l1Fees)
	fees := make([]financialServices.PreviewFee, 0, len(merged))
	for _, cf := range merged {
		level := string(customizations.LayerPlatform)
		if countrySet[cf.Code] {
			level = string(customizations.LayerCountry)
		}
		fees = append(fees, financialServices.PreviewFee{
			CatalogFeeInput: financialServices.CatalogFeeInput{
				Code: cf.Code, DefaultKind: cf.DefaultKind, DefaultAmount: cf.DefaultAmount,
				Currency: cf.Currency, Base: cf.Base, DefaultQuantity: cf.DefaultQuantity,
				CommissionEligible: cf.CommissionEligible, Taxable: cf.Taxable, Refundable: cf.Refundable,
				DisplayOrder: cf.DisplayOrder, Translations: cf.Translations, AppliesWhen: cf.AppliesWhen,
			},
			Level: level,
		})
	}
	return fees
}

// PreviewRenewal resolves the tenant's effective RENEWAL config (billing.renewal.* L0→L2 + the fee
// catalog) and composes a read-only renewal simulation (billing_role=renewal). The deposit is re-collected
// only when billing.renewal.recollect_deposit is true (then at the first_payment deposit months); the
// advance is billing.renewal.advance_rent_months; the fees are billing.renewal.fee_codes. When rentMinor
// <= 0 it returns the rent-free rules view. Implements financialServices.RenewalPreviewer.
func (a *leaseCompositionAdapter) PreviewRenewal(
	ctx context.Context,
	tenantID, leaseID sharedDomain.ID,
	rentMinor int64,
	currency, leaseType, compositionChoice string,
) (*financialServices.FirstInvoicePreview, error) {
	// Resolve the base payment profile L0→L3 (L3 = the lease's own override, in lease mode). The
	// renewal-specific knobs (recollect/advance/fee_codes) have no L3 store yet — they resolve L0→L2
	// until the generic per-lease override map (C2) lands.
	l1, l2, l3, leaseRent, leaseCurrency, leaseTypeFromLease, isLease, _, err := a.resolvePreviewLayers(ctx, tenantID, leaseID)
	if err != nil {
		return nil, err
	}
	if isLease {
		rentMinor, currency, leaseType = leaseRent, leaseCurrency, leaseTypeFromLease
	}
	profile := a.settings.Resolve(rentalDomain.DefaultPaymentProfile(), l1, l2, l3)

	// Resolve billing.renewal.* — entity (lease map, L3) > tenant (snapshot, L2) > country pack (L1) >
	// platform (L0).
	var snap tenantDomain.ConfigLayerSnapshot
	if a.configSnap != nil {
		snap, _ = a.configSnap.GetConfigLayerSnapshot(ctx, tenantID)
	}
	var leaseOv customizations.EntityOverrides
	if isLease && a.entityConfig != nil {
		leaseOv, _ = a.entityConfig.GetEntityOverrides(ctx, customizations.EntityRef{
			TenantID: tenantID, Type: customizations.EntityKindLease, ID: leaseID,
		})
	}
	var renewalL1 *tenantDomain.RenewalProfileSnapshot
	if a.renewalPack != nil {
		renewalL1, _ = a.renewalPack.GetRenewalProfileForTenant(ctx, tenantID)
	}
	var l1Recollect *bool
	var l1Advance *int
	var l1FeeCodes []string
	if renewalL1 != nil {
		l1Recollect, l1Advance, l1FeeCodes = renewalL1.RecollectDeposit, renewalL1.AdvanceRentMonths, renewalL1.FeeCodes
	}
	recollect, lvlRecollect := resolveRenewalBool(leaseOv, snap, "billing.renewal.recollect_deposit", l1Recollect)
	advance, lvlAdvance := resolveRenewalInt(leaseOv, snap, "billing.renewal.advance_rent_months", l1Advance)
	feeCodes, lvlFees := resolveRenewalStrings(leaseOv, snap, "billing.renewal.fee_codes", l1FeeCodes)

	// Sample mode may carry an UNSAVED editor override (live preview before Save); lease mode uses saved.
	if !isLease {
		if ov := financialServices.RenewalOverrideFrom(ctx); ov != nil {
			if ov.RecollectDeposit != nil {
				recollect = *ov.RecollectDeposit
			}
			if ov.AdvanceMonths != nil {
				advance = *ov.AdvanceMonths
			}
			if ov.FeeCodes != nil {
				feeCodes = *ov.FeeCodes
			}
		}
	}

	deposit := 0
	if recollect {
		deposit = profile.FirstPayment.DepositMonths
	}

	in := financialServices.PreviewProfileInput{
		Basis:         string(profile.Basis),
		Frequency:     string(profile.Frequency),
		DueDay:        profile.DueDay,
		DayOverflow:   string(profile.DueDayOverflow),
		GraceDays:     profile.GraceDays,
		LeadTimeDays:  profile.LeadTimeDays,
		DepositMonths: deposit,
		PrepaidMonths: advance,
		FeeCodes:      feeCodes,
		Provenance: map[string]string{
			"security_deposit_months": lvlRecollect,
			"advance_rent_months":     lvlAdvance,
			"fee_codes":               lvlFees,
		},
	}

	fees := a.resolvePreviewFees(ctx, tenantID)
	var out *financialServices.FirstInvoicePreview
	if rentMinor <= 0 {
		out = financialServices.ComposeRenewalRules(in, fees, currency, leaseType, compositionChoice)
	} else {
		out, err = financialServices.ComposeRenewalPreview(in, fees, rentMinor, currency, leaseType, compositionChoice, "")
		if err != nil {
			return nil, err
		}
	}
	stampLeaseScope(out, leaseID, isLease)
	return out, nil
}

// resolvePreviewLayers resolves the L1/L2 payment-profile overrides for a tenant, and — when leaseID is
// non-zero (lease mode) — the lease's L3 override plus its real rent/currency/lease_type. In sample mode
// (zero leaseID) l3 is nil and the lease fields are zero. Each read is nil-safe.
func (a *leaseCompositionAdapter) resolvePreviewLayers(
	ctx context.Context, tenantID, leaseID sharedDomain.ID,
) (l1, l2, l3 *rentalDomain.PaymentProfile, rentMinor int64, currency, leaseType string, isLease bool, lease *rentalDomain.Lease, err error) {
	if a.countryPack != nil {
		if snap, cpErr := a.countryPack.GetPaymentProfileForTenant(ctx, tenantID); cpErr == nil && snap != nil {
			p := rentalServices.SnapshotToPaymentProfile(*snap)
			l1 = &p
		}
	}
	if a.tenantDefaults != nil {
		if ld, tdErr := a.tenantDefaults.GetLeaseDefaults(ctx, tenantID); tdErr == nil && ld.PaymentProfile != nil {
			p := rentalServices.SnapshotToPaymentProfile(*ld.PaymentProfile)
			l2 = &p
		}
	}
	if !leaseID.IsZero() {
		var lErr error
		lease, lErr = a.leases.GetByIDWithTenant(ctx, leaseID, tenantID)
		if lErr != nil {
			return nil, nil, nil, 0, "", "", false, nil, fmt.Errorf("load lease %s: %w", leaseID, lErr)
		}
		l3 = a.leaseL3Override(ctx, tenantID, leaseID, lease)
		rentMinor = lease.MonthlyRent.Amount
		currency = lease.MonthlyRent.Currency
		leaseType = string(lease.LeaseType)
		isLease = true
	}
	return l1, l2, l3, rentMinor, currency, leaseType, isLease, lease, nil
}

// ─── billing.renewal.* resolution (L0 default → L2 tenant → L3 lease entity map) ──────
//
// A renewal knob resolves entity (the lease's own override map) > tenant (the config snapshot) > platform
// (the registry default). The lease map is the L3 source wired in C2.4; the tenant snapshot has no
// renewal fields until the L2 write path (C2.7), so today L2 is effectively absent and renewal knobs
// resolve entity-else-platform.

func resolveRenewalBool(leaseOv customizations.EntityOverrides, snap tenantDomain.ConfigLayerSnapshot, key string, l1 *bool) (bool, string) {
	if raw, ok := leaseOv.Get(key); ok {
		var b bool
		if json.Unmarshal(raw, &b) == nil {
			return b, string(customizations.LayerEntity)
		}
	}
	if v, ok := snap.Override(key); ok {
		if b, ok := v.(bool); ok {
			return b, string(customizations.LayerTenant)
		}
	}
	if l1 != nil {
		return *l1, string(customizations.LayerCountry)
	}
	if d, ok := customizations.Def(key); ok {
		if b, ok := d.Default.(bool); ok {
			return b, string(customizations.LayerPlatform)
		}
	}
	return false, string(customizations.LayerPlatform)
}

func resolveRenewalInt(leaseOv customizations.EntityOverrides, snap tenantDomain.ConfigLayerSnapshot, key string, l1 *int) (int, string) {
	if raw, ok := leaseOv.Get(key); ok {
		var n int
		if json.Unmarshal(raw, &n) == nil {
			return n, string(customizations.LayerEntity)
		}
	}
	if v, ok := snap.Override(key); ok {
		switch n := v.(type) {
		case int:
			return n, string(customizations.LayerTenant)
		case float64:
			return int(n), string(customizations.LayerTenant)
		}
	}
	if l1 != nil {
		return *l1, string(customizations.LayerCountry)
	}
	if d, ok := customizations.Def(key); ok {
		switch n := d.Default.(type) {
		case int:
			return n, string(customizations.LayerPlatform)
		case float64:
			return int(n), string(customizations.LayerPlatform)
		}
	}
	return 0, string(customizations.LayerPlatform)
}

func resolveRenewalStrings(leaseOv customizations.EntityOverrides, snap tenantDomain.ConfigLayerSnapshot, key string, l1 []string) ([]string, string) {
	if raw, ok := leaseOv.Get(key); ok {
		if ss := toStringSlice(raw); ss != nil {
			return ss, string(customizations.LayerEntity)
		}
	}
	if v, ok := snap.Override(key); ok {
		if ss := toStringSlice(v); ss != nil {
			return ss, string(customizations.LayerTenant)
		}
	}
	if l1 != nil {
		return l1, string(customizations.LayerCountry)
	}
	if d, ok := customizations.Def(key); ok {
		if ss := toStringSlice(d.Default); ss != nil {
			return ss, string(customizations.LayerPlatform)
		}
	}
	return nil, string(customizations.LayerPlatform)
}

// toStringSlice coerces a config value (JSON array, []string, []any, or raw JSON bytes) to []string.
func toStringSlice(v any) []string {
	switch arr := v.(type) {
	case []string:
		return arr
	case []any:
		out := make([]string, 0, len(arr))
		for _, e := range arr {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case json.RawMessage:
		var out []string
		if json.Unmarshal(arr, &out) == nil {
			return out
		}
	case []byte:
		var out []string
		if json.Unmarshal(arr, &out) == nil {
			return out
		}
	}
	return nil
}

// previewProfileProvenance derives, per payment-profile field, the highest layer that set it (matching
// the resolver's non-zero-wins merge): entity/L3 (lease) > tenant/L2 > country/L1 > platform/L0.
func previewProfileProvenance(l1, l2, l3 *rentalDomain.PaymentProfile) map[string]string {
	win := func(l1set, l2set, l3set bool) string {
		switch {
		case l3set:
			return "entity"
		case l2set:
			return "tenant"
		case l1set:
			return "country"
		default:
			return "platform"
		}
	}
	set := func(p *rentalDomain.PaymentProfile, f func(*rentalDomain.PaymentProfile) bool) bool {
		return p != nil && f(p)
	}
	field := func(f func(*rentalDomain.PaymentProfile) bool) string {
		return win(set(l1, f), set(l2, f), set(l3, f))
	}
	return map[string]string{
		"billing_basis":           field(func(p *rentalDomain.PaymentProfile) bool { return p.Basis != "" }),
		"frequency":               field(func(p *rentalDomain.PaymentProfile) bool { return p.Frequency != "" }),
		"due_day":                 field(func(p *rentalDomain.PaymentProfile) bool { return p.DueDay != 0 }),
		"day_overflow_policy":     field(func(p *rentalDomain.PaymentProfile) bool { return p.DueDayOverflow != "" }),
		"security_deposit_months": field(func(p *rentalDomain.PaymentProfile) bool { return p.FirstPayment.DepositMonths != 0 }),
		"advance_rent_months":     field(func(p *rentalDomain.PaymentProfile) bool { return p.FirstPayment.PrepaidRentMonths != nil }),
		"grace_period_days":       field(func(p *rentalDomain.PaymentProfile) bool { return p.GraceDays != nil }),
		"lead_time_days":          field(func(p *rentalDomain.PaymentProfile) bool { return p.LeadTimeDays != nil }),
	}
}

// composeFees builds the first-invoice fee lines from the resolved fee catalog,
// keeping the tenant's chosen fee codes (profile.FirstPayment.FeeCodes) that
// also pass their applies_when predicate. Nil-safe: any gap → no fees.
func (a *leaseCompositionAdapter) composeFees(
	ctx context.Context,
	tenantID sharedDomain.ID,
	lease *rentalDomain.Lease,
	profile rentalDomain.PaymentProfile,
	country string,
) []financialDomain.FeeSpec {
	if a.feeCatalog == nil {
		return nil
	}
	catalog, err := a.feeCatalog.Resolve(ctx, tenantID)
	if err != nil || len(catalog) == 0 {
		return nil
	}

	want := map[string]bool{}
	for _, c := range profile.FirstPayment.FeeCodes {
		want[c] = true
	}

	inputs := make([]financialServices.CatalogFeeInput, 0, len(catalog))
	for _, cf := range catalog {
		// An empty fee_codes list selects every catalog fee (decided: keeps the agency fee on tenants that
		// never configured a list); the preview / proforma share this rule (feeCodeSelection).
		// A per-lease amount for a catalog fee (negotiated key money, an optional application fee the agent
		// turned on) is billed even when the fee is not in the default selection: the agent entered it for
		// this lease. It differs from the default terms, so it goes through approval.
		negotiated := leaseFirstPaymentInputs(lease).FeeAmounts[cf.Code] > 0
		if len(want) > 0 && !want[cf.Code] && !negotiated {
			continue // tenant did not select this fee for the first payment
		}
		inputs = append(inputs, financialServices.CatalogFeeInput{
			Code:               cf.Code,
			DefaultKind:        cf.DefaultKind,
			DefaultAmount:      cf.DefaultAmount,
			Currency:           cf.Currency,
			Base:               cf.Base,
			DefaultQuantity:    cf.DefaultQuantity,
			CommissionEligible: cf.CommissionEligible,
			Taxable:            cf.Taxable,
			Refundable:         cf.Refundable,
			DisplayOrder:       cf.DisplayOrder,
			Translations:       cf.Translations,
			AppliesWhen:        cf.AppliesWhen,
		})
	}

	fees, err := financialServices.ComposeFees(inputs, financialServices.FeeCompositionContext{
		LeaseType:         lease.LeaseType,
		MonthlyRent:       lease.MonthlyRent.Amount,
		LeaseMonths:       leaseTermMonths(lease.StartDate, lease.EndDate),
		PrepaidMonths:     profile.FirstPayment.EffectivePrepaidRentMonths(profile.Frequency),
		BillingRole:       string(financialDomain.BillingRoleFirst),
		CompositionChoice: lease.FirstPaymentCompositionChoice,
		Locale:            "",
		QuantityByCode:    leaseFirstPaymentInputs(lease).FeeQuantities,
		AmountByCode:      leaseFirstPaymentInputs(lease).FeeAmounts,
	})
	if err != nil {
		return nil
	}
	return fees
}

// leaseFirstPaymentInputs returns the lease's per-lease first-payment inputs (never nil).
func leaseFirstPaymentInputs(lease *rentalDomain.Lease) rentalDomain.FirstPaymentInputs {
	if lease == nil || lease.Settings == nil || lease.Settings.FirstPayment == nil {
		return rentalDomain.FirstPaymentInputs{}
	}
	return *lease.Settings.FirstPayment
}

// leaseCustomFirstPaymentLines maps the lease's one-time fees and discounts (rental_conditions.fees.
// one_time_fees, entered per lease) to first-invoice custom lines. Zero / negative amounts are skipped.
func leaseCustomFirstPaymentLines(lease *rentalDomain.Lease) []financialServices.CustomFirstPaymentLine {
	if lease == nil || len(lease.RentalConditions.Fees.OneTimeFees) == 0 {
		return nil
	}
	out := make([]financialServices.CustomFirstPaymentLine, 0, len(lease.RentalConditions.Fees.OneTimeFees))
	for _, f := range lease.RentalConditions.Fees.OneTimeFees {
		if f.Amount.Amount <= 0 {
			continue
		}
		out = append(out, financialServices.CustomFirstPaymentLine{Label: f.Name, Amount: f.Amount.Amount, Discount: f.Discount})
	}
	return out
}

// lineOrderKey is the configured first-invoice line order (registry knob).
const lineOrderKey = "billing.first_payment.line_order"

// resolveLineOrder resolves billing.first_payment.line_order: tenant (L2) override, else the platform
// default (empty = the composed order). Nil-safe: no snapshot reader → default.
func (a *leaseCompositionAdapter) resolveLineOrder(ctx context.Context, tenantID sharedDomain.ID) []string {
	var snap tenantDomain.ConfigLayerSnapshot
	if a.configSnap != nil {
		if s, err := a.configSnap.GetConfigLayerSnapshot(ctx, tenantID); err == nil {
			snap = s
		}
	}
	order, _ := resolveRenewalStrings(customizations.EntityOverrides{}, snap, lineOrderKey, nil)
	return order
}

// leaseTermMonths returns the whole-month lease term (minimum 1). The end date is the lease's last day
// (inclusive): 1 Dec 2026 → 30 Nov 2027 is 12 months, as is 1 Sep 2026 → 1 Sep 2027.
func leaseTermMonths(start, end time.Time) int {
	end = end.AddDate(0, 0, 1)
	m := (end.Year()-start.Year())*12 + int(end.Month()-start.Month())
	if m < 1 {
		return 1
	}
	return m
}

func (a *leaseCompositionAdapter) ResolveFirstInvoice(ctx context.Context, leaseID, tenantID, activatedBy sharedDomain.ID) (financialServices.GenerateFirstInvoiceInput, bool, error) {
	var empty financialServices.GenerateFirstInvoiceInput

	lease, err := a.leases.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return empty, false, err
	}
	// IF-9 — per-lease ledger-feeder exclusivity: the invoice lifecycle (this
	// generator, plus InvoiceLedgerPoster) owns exactly the leases marked
	// BillingModeInvoice; BillingModeSchedule leases are fed by the legacy
	// schedule-driven projection and must see NO activity from this path at
	// all — no first invoice, and (IF-13) no renter_account either. Without
	// this gate, a schedule-mode lease reactivated after the global
	// IsInvoiceGenerationEnabled flag flips ON would otherwise get a First
	// Invoice + renter_account it was never meant to have.
	if lease.BillingMode != rentalDomain.BillingModeInvoice {
		return empty, false, nil
	}
	if lease.RenterID == nil || lease.RenterID.IsEmpty() {
		return empty, false, nil // no renter on the lease
	}
	renter, err := a.renters.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
	if err != nil {
		return empty, false, err
	}
	// invoice client_id is a SOFT reference (fk_invoices_client → identity.users
	// was dropped in migration 20260808051128) and is the renter's stable PROFILE id
	// (rental.renters.id): it exists before any portal login and is the id that
	// statements, the ledger poster's GetByRenterID account resolution, and the
	// invoice numberer all key on. A user-less renter (the common go-forward case on
	// migrated tenants) is still billed — the profile id is always a valid client.
	// (It formerly substituted the portal user id when present, which made the billing
	// party depend on login state; that is retired and backfilled — see migration
	// 20260924203749.)
	clientID := renter.GetID()

	// First-payment profile — full G5 resolution: platform default (L0) <
	// country-pack (L1, IF-12) < tenant lease_defaults (L2) < per-lease
	// override (L3). Each read is nil-safe and swallows failures (falls
	// through to the layers below), matching CountryPackReader's own "no
	// contribution" convention — a missing/erroring reader degrades to the
	// prior behaviour rather than failing activation.
	var countryProfile *rentalDomain.PaymentProfile
	if a.countryPack != nil {
		if snap, cpErr := a.countryPack.GetPaymentProfileForTenant(ctx, tenantID); cpErr == nil && snap != nil {
			p := rentalServices.SnapshotToPaymentProfile(*snap)
			countryProfile = &p
		}
	}
	var tenantProfile *rentalDomain.PaymentProfile
	if a.tenantDefaults != nil {
		if ld, tdErr := a.tenantDefaults.GetLeaseDefaults(ctx, tenantID); tdErr == nil && ld.PaymentProfile != nil {
			p := rentalServices.SnapshotToPaymentProfile(*ld.PaymentProfile)
			tenantProfile = &p
		}
	}
	// A direct lease (migration / already-running) carries no first invoice.
	inputs := leaseFirstPaymentInputs(lease)
	if inputs.Skip {
		return empty, false, nil
	}

	leaseOverride := a.leaseL3Override(ctx, tenantID, leaseID, lease)
	profile := a.settings.Resolve(rentalDomain.DefaultPaymentProfile(), countryProfile, tenantProfile, leaseOverride)

	depositMonths := profile.FirstPayment.DepositMonths
	prepaidMonths := profile.FirstPayment.EffectivePrepaidRentMonths(profile.Frequency)

	country := ""
	if a.country != nil {
		if c, cErr := a.country.GetCountry(ctx, tenantID); cErr == nil {
			country = c
		}
	}

	// IF-13: resolve the property's owner so FirstInvoiceOnActivation's
	// ensure-account step can create the renter_account. Best-effort: a
	// lookup failure just leaves OwnerID empty (handled non-fatally there).
	var ownerID sharedDomain.ID
	if a.properties != nil {
		if prop, pErr := a.properties.FindByID(ctx, lease.PropertyID); pErr == nil && prop != nil {
			ownerID = prop.OwnerID
		}
	}

	in := financialServices.GenerateFirstInvoiceInput{
		TenantID:      tenantID,
		By:            activatedBy,
		LeaseID:       leaseID,
		ClientID:      clientID,
		ClientName:    renter.GetFullName(),
		ClientEmail:   renter.Email,
		Currency:      lease.MonthlyRent.Currency,
		Country:       country,
		LeaseType:     lease.LeaseType,
		MonthlyRent:   lease.MonthlyRent,
		DepositMonths: depositMonths,
		PrepaidMonths: prepaidMonths,
		Fees:          a.composeFees(ctx, tenantID, lease, profile, country), // G5 catalog-driven fees
		CustomLines:   leaseCustomFirstPaymentLines(lease),
		LineOrder:     a.resolveLineOrder(ctx, tenantID),
		PeriodStart:   lease.StartDate,
		DueDate:       lease.StartDate, // first payment due at contract start (decision #9)

		// IF-13 renter_account ensure-step fields.
		RenterID:        renter.GetID(),
		RenterPhone:     renter.Phone,
		PropertyID:      lease.PropertyID,
		OwnerID:         ownerID,
		UnitID:          lease.UnitID,
		EngagementID:    lease.EngagementID,
		SecurityDeposit: lease.SecurityDeposit,
	}
	if in.DepositMonths == 0 && in.PrepaidMonths == 0 && len(in.Fees) == 0 && len(in.CustomLines) == 0 {
		return empty, false, nil // nothing to bill on the first invoice
	}
	return in, true, nil
}

// wireFirstInvoiceGeneration constructs and subscribes the go-forward First
// Invoice generator to rental.lease.activated (flag-gated, default OFF). Best-
// effort: logs and skips if a required dependency is unavailable.
func wireFirstInvoiceGeneration(app *bootstrap.Application, m *FinancialModule) error {
	rentalRepo, ok := bootstrap.GetTypedRepo[rentalDomain.RentalRepository](app.RepositoryRegistry, "rental.rental")
	if !ok {
		app.Logger.Warn("First Invoice generation not wired: rental.rental repository unavailable")
		return nil
	}

	var country financialServices.TenantCountryReader
	if raw := app.RepositoryRegistry.Get("tenant.tenant"); raw != nil {
		if r, ok := raw.(financialServices.TenantCountryReader); ok {
			country = r
		}
	}

	// IF-12 — the L1 country-pack payment profile reader. Registered by the
	// Tenant module (priority 0, starts before Financial's priority 10) under
	// "tenant.countryPackReader". Absence is non-fatal: the resolver falls
	// through to platform default + lease override, matching pre-IF-12
	// behaviour, and is logged so a missing wiring doesn't fail silently.
	countryPack, ok := bootstrap.GetTyped[paymentProfileReader](app.ServiceRegistry, "tenant.countryPackReader")
	if !ok {
		app.Logger.Warn("First Invoice generation: tenant.countryPackReader unavailable — country-pack (L1) payment profile will not be consulted")
	}
	// Same reader also provides the L1 renewal defaults (billing.renewal.*). Nil-safe.
	renewalPack, _ := bootstrap.GetTyped[renewalPackReader](app.ServiceRegistry, "tenant.countryPackReader")

	// By-CODE country-pack reader for the platform-admin country first-invoice simulator (no tenant).
	// Absence is non-fatal: the simulator composes from the L0 platform defaults only.
	countryByCode, ok := bootstrap.GetTyped[countryPackByCodeReader](app.ServiceRegistry, "tenant.countryPackByCodeReader")
	if !ok {
		app.Logger.Warn("First Invoice generation: tenant.countryPackByCodeReader unavailable — country first-invoice simulator will use platform defaults only")
	}

	// IF-13 — property repository, needed to resolve the lease's OwnerID for
	// the renter_account ensure-step. Registered by the Property module
	// (priority 7, starts before Financial's priority 10).
	propertyRepo, ok := bootstrap.GetTypedRepo[propertyOwnerReader](app.RepositoryRegistry, "property.property")
	if !ok {
		app.Logger.Warn("First Invoice generation: property.property repository unavailable — renter_account OwnerID will not be resolved")
	}

	// G5 — the merged fee-catalog resolver (registered by the Tenant module).
	// Absence is non-fatal: no fee lines (deposit+prepaid only).
	feeCatalog, ok := bootstrap.GetTyped[feeCatalogReader](app.ServiceRegistry, "tenant.feeCatalogResolver")
	if !ok {
		app.Logger.Warn("First Invoice generation: tenant.feeCatalogResolver unavailable — catalog fees will not be composed")
	}

	// G5 — the tenant lease_defaults reader for the L2 payment-profile override.
	// The tenant repository (registered under "tenant.tenant") implements
	// GetLeaseDefaults. Absence is non-fatal: the resolver falls through to
	// L0 → L1 → L3 (the pre-G5 first-invoice behaviour).
	tenantDefaults, ok := bootstrap.GetTypedRepo[leaseDefaultsReader](app.RepositoryRegistry, "tenant.tenant")
	if !ok {
		app.Logger.Warn("First Invoice generation: tenant.tenant lease-defaults reader unavailable — tenant (L2) payment profile will not be consulted")
	}

	// configSnap — the tenant L2 override snapshot reader for billing.renewal.* resolution. Same
	// "tenant.tenant" repo. Absence is non-fatal: renewal knobs resolve at L0.
	configSnap, _ := bootstrap.GetTypedRepo[configSnapshotReader](app.RepositoryRegistry, "tenant.tenant")

	// entityConfig — the centralized L3 entity-override store (C2). Absence is non-fatal: the lease L3
	// override falls back to the legacy lease.Settings (dual-read).
	entityConfig, _ := bootstrap.GetTyped[customizations.EntityConfigReader](app.ServiceRegistry, EntityConfigStoreName)

	resolver := &leaseCompositionAdapter{
		leases:         rentalRepo.Leases(),
		renters:        rentalRepo.RenterProfiles(),
		settings:       rentalServices.NewLeaseSettingsResolver(),
		country:        country,
		countryPack:    countryPack,
		countryByCode:  countryByCode,
		tenantDefaults: tenantDefaults,
		properties:     propertyRepo,
		feeCatalog:     feeCatalog,
		configSnap:     configSnap,
		renewalPack:    renewalPack,
		entityConfig:   entityConfig,
	}
	// Expose the read-only first-invoice simulator (CFG A1c): same adapter, resolving L0→L2 for a
	// sample rent + lease type. Consumed by GET /api/v1/config/first-invoice.
	app.ServiceRegistry.MustRegister(financialServices.FirstInvoicePreviewerName, financialServices.FirstInvoicePreviewer(resolver))
	// Expose the read-only renewal simulator (billing.renewal.*). Consumed by GET /api/v1/config/renewal.
	app.ServiceRegistry.MustRegister(financialServices.RenewalPreviewerName, financialServices.RenewalPreviewer(resolver))
	// Expose the platform-admin COUNTRY first-invoice simulator (L0→L1, no tenant). Consumed by
	// GET /api/v1/admin/config/countries/:code/first-invoice.
	app.ServiceRegistry.MustRegister(financialServices.CountryFirstInvoicePreviewerName, financialServices.CountryFirstInvoicePreviewer(resolver))

	generator := financialServices.NewFirstInvoiceGenerator(m.invoiceRepo)
	if m.invoiceNumberer != nil {
		generator = generator.WithNumberer(m.invoiceNumberer)
	}
	// Same outbox store instance InvoiceService uses: single emission point
	// for invoice.created so the G4 renter-AR ledger charge and PDF rendering
	// subscribers fire for activation invoices too (docs/BACKLOG.md — closes
	// the activation-path gap).
	generator = generator.WithOutbox(app.OutboxStore)

	// sqlc pilot WRITE path (Track C — GORM-exit) for activation invoices: route
	// Generate onto its own database.RunInTenantTx. The pgx write path is
	// mandatory (Phase 0 — §5.5a; the GORM write path was retired), so the pool +
	// numberer are wired in every runtime.
	if app.PilotPgxPool != nil && m.invoiceNumberer != nil {
		if writer, ok := m.invoiceRepo.(financialServices.FirstInvoicePgxWriter); ok {
			generator = generator.WithSQLCPilot(
				database.NewPgxTxManager(app.PilotPgxPool),
				writer,
			)
			app.Logger.Info("First invoice generator: sqlc pilot WRITE path wired (pgx mandatory)")
		}
	}

	onActivation := financialServices.NewFirstInvoiceOnActivation(
		resolver, generator, rlsRunner{pool: app.PilotPgxPool},
		func() bool { return sharedConfig.GetGlobalFlags().IsInvoiceGenerationEnabled() },
		app.Logger,
	)
	// IF-13 — ensure the renter_account exists before generating. m.renterAccountService
	// is already constructed earlier in FinancialModule.Startup (see financial.go) and
	// structurally satisfies RenterAccountEnsurer.
	if m.renterAccountService != nil {
		onActivation = onActivation.WithRenterAccountEnsurer(m.renterAccountService)
	} else {
		app.Logger.Warn("First Invoice generation: renterAccountService unavailable — go-forward invoice-mode leases will not get a renter_account")
	}
	// Phase 8 (lease-activation-flow design §9) — also materialize the First
	// Invoice at lease SIGN time (pre-activation), reusing onActivation's
	// orchestration unchanged (OnLeaseSigned is a thin alias — see
	// FirstInvoiceOnActivation.OnLeaseSigned). rental.leaseService was already
	// registered during Rental module Startup (priority 11), which runs before
	// this RegisterEventHandlers phase; absence is non-fatal (invoice-mode
	// leases just keep generating on activation only, pre-Phase-8 behaviour).
	if leaseService, ok := bootstrap.GetTyped[*rentalServices.LeaseService](app.ServiceRegistry, "rental.leaseService"); ok {
		leaseService.WithFirstInvoiceOnSign(onActivation)
		app.Logger.Info("Wired First Invoice pre-activation (sign-time) generation onto rental.leaseService")
	} else {
		app.Logger.Warn("First Invoice pre-activation (sign-time) generation not wired: rental.leaseService unavailable")
	}
	// Phase 2 (prospect-to-renter migration) — materialize the pre-activation
	// First Invoice as a DRAFT at create_lease (OnLeaseCreated), issued later
	// at sign by the hook wired just above. rental.prospectService was already
	// registered during Rental module Startup, which runs before this
	// RegisterEventHandlers phase; absence is non-fatal (create_lease just
	// keeps not drafting a First Invoice — it is still generated at sign).
	if prospectSvc, ok := bootstrap.GetTyped[*rentalServices.ProspectService](app.ServiceRegistry, "rental.prospectService"); ok {
		prospectSvc.SetFirstInvoiceDraftGenerator(firstInvoiceDraftGeneratorAdapter{onActivation: onActivation})
		app.Logger.Info("Wired First Invoice pre-activation (create_lease draft) generation onto rental.prospectService")
	} else {
		app.Logger.Warn("First Invoice pre-activation (create_lease draft) generation not wired: rental.prospectService unavailable")
	}

	handler := financialEvents.NewFirstInvoiceOnLeaseActivatedHandler(onActivation, app.Logger)

	eventBus := app.EventSystem.GetEventBus()
	if err := eventBus.Subscribe(handler.GetEventType(), handler); err != nil {
		return fmt.Errorf("subscribe first-invoice lease.activated handler: %w", err)
	}
	app.Logger.Info("Registered go-forward First Invoice generator (rental.lease.activated, flag-gated, default OFF)",
		sharedDomain.Field{Key: "event_type", Value: handler.GetEventType()})
	return nil
}
