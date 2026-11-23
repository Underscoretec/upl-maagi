package services

import (
	"context"
	"encoding/json"
	"fmt"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// FirstInvoicePreviewerName is the ServiceRegistry key for the FirstInvoicePreviewer.
const FirstInvoicePreviewerName = "financial.firstInvoicePreviewer"

// FirstInvoicePreviewer resolves a tenant's effective first-invoice config (L0→L2 payment profile +
// fee catalog) and composes a read-only simulation for a sample rent + lease type. Implemented by a
// bootstrap adapter that owns the cross-module readers; consumed by the preview endpoint.
// A zero leaseID means "sample mode" — compose from the tenant's effective config (L0→L2) for the given
// rent/lease_type. A non-zero leaseID means "lease mode" — load that lease and resolve through L3 (the
// lease's own overrides), using the lease's real rent/type; rent/leaseType args are then ignored.
type FirstInvoicePreviewer interface {
	PreviewFirstInvoice(ctx context.Context, tenantID, leaseID sharedDomain.ID, rentMinor int64, currency, leaseType, compositionChoice string) (*FirstInvoicePreview, error)
}

// FirstInvoicePreviewOverride carries UNSAVED editor values for a sample-mode preview: the admin is
// editing the first-payment composition and wants the preview to reflect those edits before saving.
// Each field is a pointer so "not set" (nil) leaves the resolved/saved value in place. It is request-
// scoped and only honored in sample mode (no lease); lease mode always uses the lease's real values.
type FirstInvoicePreviewOverride struct {
	DepositMonths  *int
	PrepaidMonths  *int
	FeeCodes       *[]string
	LeaseMonths    *int               // term for registration (percent of rent × term)
	QuantityByCode map[string]float64 // e.g. stamp-duty page count
	AmountByCode   map[string]int64   // e.g. monthly charges-locatives amount
	CustomLines    []CustomFirstPaymentLine
}

type fiPreviewOverrideKey struct{}

// WithFirstInvoiceOverride returns a context carrying an unsaved-preview override (nil ov is a no-op).
func WithFirstInvoiceOverride(ctx context.Context, ov *FirstInvoicePreviewOverride) context.Context {
	if ov == nil {
		return ctx
	}
	return context.WithValue(ctx, fiPreviewOverrideKey{}, ov)
}

// FirstInvoiceOverrideFrom returns the unsaved-preview override on ctx, or nil when none was set.
func FirstInvoiceOverrideFrom(ctx context.Context) *FirstInvoicePreviewOverride {
	ov, _ := ctx.Value(fiPreviewOverrideKey{}).(*FirstInvoicePreviewOverride)
	return ov
}

// RenewalPreviewOverride carries UNSAVED editor values for a sample-mode renewal preview (the renewal
// knobs: recollect_deposit, advance_rent_months, fee_codes). Each pointer is applied only when set, and
// only in sample mode. RecollectDeposit=true collects the resolved first-payment deposit at renewal.
type RenewalPreviewOverride struct {
	RecollectDeposit *bool
	AdvanceMonths    *int
	FeeCodes         *[]string
}

type renewalPreviewOverrideKey struct{}

// WithRenewalOverride returns a context carrying an unsaved renewal-preview override (nil ov is a no-op).
func WithRenewalOverride(ctx context.Context, ov *RenewalPreviewOverride) context.Context {
	if ov == nil {
		return ctx
	}
	return context.WithValue(ctx, renewalPreviewOverrideKey{}, ov)
}

// RenewalOverrideFrom returns the unsaved renewal-preview override on ctx, or nil when none was set.
func RenewalOverrideFrom(ctx context.Context) *RenewalPreviewOverride {
	ov, _ := ctx.Value(renewalPreviewOverrideKey{}).(*RenewalPreviewOverride)
	return ov
}

// RenewalPreviewerName is the ServiceRegistry key for the RenewalPreviewer.
const RenewalPreviewerName = "financial.renewalPreviewer"

// RenewalPreviewer resolves a tenant's effective RENEWAL config (billing.renewal.* + fee catalog) and
// composes a read-only renewal simulation. Same contract as FirstInvoicePreviewer, billing_role=renewal.
type RenewalPreviewer interface {
	PreviewRenewal(ctx context.Context, tenantID, leaseID sharedDomain.ID, rentMinor int64, currency, leaseType, compositionChoice string) (*FirstInvoicePreview, error)
}

// CountryFirstInvoicePreviewerName is the ServiceRegistry key for the CountryFirstInvoicePreviewer.
const CountryFirstInvoicePreviewerName = "financial.countryFirstInvoicePreviewer"

// CountryFirstInvoicePreviewer composes a first-invoice simulation from a COUNTRY's L0→L1 effective config
// (platform defaults + the country pack) — no tenant, no L2/L3. It powers the platform-admin country-config
// editor's embedded simulator. Resolved values carry only platform|country provenance. A zero/empty rent
// means "rules-only" mode (no computed amounts). Implemented by the same bootstrap adapter that owns the
// cross-module country-pack reader; it reuses the identical pure composition engine as the tenant previewer.
type CountryFirstInvoicePreviewer interface {
	PreviewCountryFirstInvoice(ctx context.Context, country string, rentMinor int64, currency, leaseType, compositionChoice string) (*FirstInvoicePreview, error)
}

// first_invoice_preview.go — the read-only "first-invoice simulator" core. Given the RESOLVED effective
// config (payment profile + fee catalog, each with layer provenance) and a sample rent + lease type, it
// returns both the RULES (each fee's kind/amount/base/applies_when + whether it applied and why) and the
// COMPUTED composition. This is what a settings simulator/visualizer renders. Pure — no I/O; the caller
// (bootstrap adapter) resolves the layers + provenance and feeds them in, keeping this free of the
// rental/tenant modules.

// PreviewProfileField is one resolved payment-profile value + the layer that won it.
type PreviewProfileField struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
	Level string `json:"level"` // platform | country | tenant | entity
}

// PreviewFee wraps a resolved catalog fee rule with the layer that defined it.
type PreviewFee struct {
	CatalogFeeInput
	Level string // platform | country | tenant
}

// PreviewFeeRule is a fee's RULE plus whether/why it applied for the given context + its computed amount.
type PreviewFeeRule struct {
	Code          string          `json:"code"`
	Kind          string          `json:"kind"`   // fixed | percent_of_monthly_rent | percent_of_base | fixed_per_unit | operator_input
	Amount        string          `json:"amount"` // minor units (fixed) OR basis points (percent)
	Base          string          `json:"base,omitempty"`
	AppliesWhen   json.RawMessage `json:"applies_when,omitempty"`
	Level         string          `json:"level"`              // provenance: layer that defined the fee
	InFeeCodes    bool            `json:"in_fee_codes"`       // selected by first_payment.fee_codes
	AppliesHere   bool            `json:"applies_here"`       // applies_when matches THIS context (lease type/rent/track), regardless of selection
	OperatorInput bool            `json:"operator_input"`     // amount is negotiated per lease (not auto-composed), e.g. key money
	Quantity      float64         `json:"quantity,omitempty"` // default_quantity (fixed_per_unit, e.g. 15 stamp pages)
	Applied       bool            `json:"applied"`            // selected AND applies_when matches AND not operator_input
	Reason        string          `json:"reason,omitempty"`
	ComputedMinor int64           `json:"computed_minor,omitempty"` // this fee's amount for the sample rent, when applied
}

// PreviewLine is one composed invoice line.
type PreviewLine struct {
	Code           string  `json:"code"`
	Description    string  `json:"description"`
	Kind           string  `json:"kind"`
	Quantity       float64 `json:"quantity"`
	UnitPriceMinor int64   `json:"unit_price_minor"`
	TotalMinor     int64   `json:"total_minor"`
	// Translations are the catalog fee's labels by locale (absent for deposit, advance rent and custom
	// lines). Description is in the document language; the UI picks its own locale from here.
	Translations map[string]string `json:"translations,omitempty"`
}

// FirstInvoicePreview is the simulator payload: resolved rules (with provenance) + the computed result.
// When RulesOnly is true (no sample rent supplied), only ProfileRules + FeeRules are populated — the rent
// -dependent fields (per-fee Applied/ComputedMinor, Lines, TotalMinor) are left zero.
type FirstInvoicePreview struct {
	BillingRole       string                `json:"billing_role"`       // first | renewal
	LeaseID           string                `json:"lease_id,omitempty"` // set in lease mode (resolved through L3)
	Scope             string                `json:"scope"`              // "sample" (L0→L2) | "lease" (L0→L3)
	LeaseType         string                `json:"lease_type"`
	CompositionChoice string                `json:"composition_choice,omitempty"`
	RulesOnly         bool                  `json:"rules_only,omitempty"`
	MonthlyRentMinor  int64                 `json:"monthly_rent_minor"`
	Currency          string                `json:"currency"`
	DepositMonths     int                   `json:"deposit_months"`
	PrepaidMonths     int                   `json:"prepaid_months"`
	ProfileRules      []PreviewProfileField `json:"profile_rules"`
	FeeRules          []PreviewFeeRule      `json:"fee_rules"`
	Lines             []PreviewLine         `json:"lines"`
	TotalMinor        int64                 `json:"total_minor"`
}

// PreviewProfileInput is the resolved payment profile the preview composes from (effective values +
// per-field provenance). PrepaidMonths is the already-cadence-resolved effective value.
type PreviewProfileInput struct {
	Basis         string
	Frequency     string
	DueDay        int
	DayOverflow   string
	GraceDays     *int
	LeadTimeDays  *int
	DepositMonths int
	PrepaidMonths int
	FeeCodes      []string
	// LeaseMonths is the term used for term-based fees (percent_of_base with base=monthly_rent_times_
	// lease_months, e.g. registration). Sample previews default to 12 (1 year); 0 falls back to 1.
	LeaseMonths int
	// QuantityByCode overrides a fee's unit quantity for the sim (e.g. stamp-duty page count).
	QuantityByCode map[string]float64
	// AmountByCode overrides a fee's fixed unit amount for the sim (e.g. the monthly charges-locatives amount).
	AmountByCode map[string]int64
	// CustomLines are the lease's (or unsaved editor's) one-time custom fees and discounts.
	CustomLines []CustomFirstPaymentLine
	// LineOrder is the configured line order (billing.first_payment.line_order).
	LineOrder []string
	// Provenance maps a profile field name (e.g. "security_deposit_months") to the winning layer.
	Provenance map[string]string
}

// ComposeFirstInvoicePreview builds the first-invoice simulator payload.
func ComposeFirstInvoicePreview(
	profile PreviewProfileInput,
	catalog []PreviewFee,
	rentMinor int64,
	currency, leaseType, compositionChoice, locale string,
) (*FirstInvoicePreview, error) {
	return composePreview(profile, catalog, rentMinor, currency, leaseType, compositionChoice, locale, domain.BillingRoleFirst)
}

// ComposeRenewalPreview builds the renewal simulator payload (billing_role=renewal). Same composition
// engine as the first invoice; the caller resolves the renewal profile (advance + recollect_deposit +
// renewal fee_codes) and feeds it in.
func ComposeRenewalPreview(
	profile PreviewProfileInput,
	catalog []PreviewFee,
	rentMinor int64,
	currency, leaseType, compositionChoice, locale string,
) (*FirstInvoicePreview, error) {
	return composePreview(profile, catalog, rentMinor, currency, leaseType, compositionChoice, locale, domain.BillingRoleRenewal)
}

// composePreview is the role-generic composed-preview core.
func composePreview(
	profile PreviewProfileInput,
	catalog []PreviewFee,
	rentMinor int64,
	currency, leaseType, compositionChoice, locale string,
	role domain.BillingRole,
) (*FirstInvoicePreview, error) {
	rent := sharedDomain.NewMoneyFromMinorUnits(rentMinor, currency)

	// 1. Select the catalog down to the profile's first_payment.fee_codes, then let ComposeFees apply
	//    the applies_when gate + skip operator_input — exactly the live first-invoice fee path.
	codeSet := feeCodeSelection(profile.FeeCodes, catalog, role)
	// A per-lease amount for a catalog fee (negotiated key money, an optional fee the agent turned on) is
	// billed even when the fee is not in the default selection — same rule as the live first-invoice composer.
	for _, pf := range catalog {
		if profile.AmountByCode[pf.Code] > 0 {
			codeSet[pf.Code] = true
		}
	}
	selected := make([]CatalogFeeInput, 0, len(catalog))
	for _, pf := range catalog {
		if codeSet[pf.Code] {
			selected = append(selected, pf.CatalogFeeInput)
		}
	}
	leaseMonths := profile.LeaseMonths
	if leaseMonths <= 0 {
		leaseMonths = 1
	}
	fctx := FeeCompositionContext{
		LeaseType:         leaseType,
		MonthlyRent:       rentMinor,
		LeaseMonths:       leaseMonths,
		PrepaidMonths:     profile.PrepaidMonths,
		BillingRole:       string(role),
		CompositionChoice: compositionChoice,
		Locale:            locale,
		// Per-fee overrides (page count for stamp duty, monthly amount for charges locatives, the
		// negotiated key money) — applied inside ComposeFees, same as the real first invoice.
		QuantityByCode: profile.QuantityByCode,
		AmountByCode:   profile.AmountByCode,
	}
	appliedSpecs, err := ComposeFees(selected, fctx)
	if err != nil {
		return nil, fmt.Errorf("compose fees: %w", err)
	}

	// 2. Compose the invoice (deposit + prepaid + applied fees), no persistence.
	inv, err := BuildInvoicePreview(GenerateFirstInvoiceInput{
		Currency:      currency,
		LeaseType:     leaseType,
		MonthlyRent:   rent,
		DepositMonths: profile.DepositMonths,
		PrepaidMonths: profile.PrepaidMonths,
		Fees:          appliedSpecs,
		CustomLines:   profile.CustomLines,
		LineOrder:     profile.LineOrder,
	}, role, "preview")
	if err != nil {
		return nil, err
	}

	// 3. Index the composed lines (for per-fee computed amounts + the Lines list).
	lineByCode := make(map[string]domain.InvoiceItem, len(inv.Items))
	lines := make([]PreviewLine, 0, len(inv.Items))
	translationsByCode := make(map[string]map[string]string, len(catalog))
	for _, pf := range catalog {
		if len(pf.Translations) > 0 {
			translationsByCode[pf.Code] = pf.Translations
		}
	}
	for _, it := range inv.Items {
		lineByCode[it.Code] = it
		lines = append(lines, PreviewLine{
			Code: it.Code, Description: it.Description, Kind: string(it.Kind),
			Quantity: it.Quantity, UnitPriceMinor: it.UnitPrice.Amount, TotalMinor: it.TotalPrice.Amount,
			Translations: translationsByCode[it.Code],
		})
	}
	applied := make(map[string]bool, len(appliedSpecs))
	for _, s := range appliedSpecs {
		applied[s.Code] = true
	}

	// 4. Build the per-fee RULE view over the FULL catalog (so excluded fees show WHY they didn't apply).
	pctx := customizations.PredicateContext{
		LeaseType: leaseType, MonthlyRent: rentMinor,
		BillingRole: string(role), CompositionChoice: compositionChoice,
	}
	feeRules := make([]PreviewFeeRule, 0, len(catalog))
	for _, pf := range catalog {
		r := PreviewFeeRule{
			Code: pf.Code, Kind: pf.DefaultKind, Amount: pf.DefaultAmount, Base: pf.Base,
			AppliesWhen: pf.AppliesWhen, Level: pf.Level, InFeeCodes: codeSet[pf.Code],
			// AppliesHere reflects ONLY the fee's applies_when against this context (lease type/rent/track),
			// independent of whether it is currently selected — so the UI can grey a commercial-only fee
			// (key money) on a residential lease instead of showing it as "selected".
			AppliesHere:   appliesWhenMatches(pf.AppliesWhen, pctx),
			OperatorInput: domain.CalcKind(pf.DefaultKind) == domain.CalcKindOperatorInput,
			Quantity:      pf.DefaultQuantity,
			Applied:       applied[pf.Code],
		}
		switch {
		case !r.InFeeCodes:
			r.Reason = "not selected in fee_codes"
		case r.OperatorInput && !r.Applied:
			r.Reason = "operator-input fee (added per lease, not auto-composed)"
		case !r.Applied:
			r.Reason = fmt.Sprintf("excluded by applies_when for lease_type=%q", leaseType)
		}
		if r.Applied {
			r.ComputedMinor = lineByCode[pf.Code].TotalPrice.Amount
		}
		feeRules = append(feeRules, r)
	}

	return &FirstInvoicePreview{
		BillingRole: string(role), Scope: "sample",
		LeaseType: leaseType, CompositionChoice: compositionChoice,
		MonthlyRentMinor: rentMinor, Currency: currency,
		DepositMonths: profile.DepositMonths, PrepaidMonths: profile.PrepaidMonths,
		ProfileRules: buildProfileRules(profile),
		FeeRules:     feeRules,
		Lines:        lines,
		TotalMinor:   inv.TotalAmount.Amount,
	}, nil
}

// ComposeFirstInvoiceRules returns the RULE view only — profile rules + fee rules (code/kind/amount/base/
// applies_when + provenance + whether each is selected for the first payment) — with NO computed amounts.
// This backs the rent-free simulator response (GET /config/first-invoice with no rent). Rent-dependent
// semantics (Applied/ComputedMinor, Lines, TotalMinor) are intentionally left unset; a fee's Reason only
// records the rent-INDEPENDENT exclusions (not selected, operator-input) — applies_when evaluation needs a
// rent and is deferred to the computed path.
func ComposeFirstInvoiceRules(
	profile PreviewProfileInput,
	catalog []PreviewFee,
	currency, leaseType, compositionChoice string,
) *FirstInvoicePreview {
	return composeRules(profile, catalog, currency, leaseType, compositionChoice, domain.BillingRoleFirst)
}

// ComposeRenewalRules is the rent-free rule view for a renewal (billing_role=renewal).
func ComposeRenewalRules(
	profile PreviewProfileInput,
	catalog []PreviewFee,
	currency, leaseType, compositionChoice string,
) *FirstInvoicePreview {
	return composeRules(profile, catalog, currency, leaseType, compositionChoice, domain.BillingRoleRenewal)
}

func composeRules(
	profile PreviewProfileInput,
	catalog []PreviewFee,
	currency, leaseType, compositionChoice string,
	role domain.BillingRole,
) *FirstInvoicePreview {
	codeSet := feeCodeSelection(profile.FeeCodes, catalog, role)
	feeRules := make([]PreviewFeeRule, 0, len(catalog))
	for _, pf := range catalog {
		r := PreviewFeeRule{
			Code: pf.Code, Kind: pf.DefaultKind, Amount: pf.DefaultAmount, Base: pf.Base,
			AppliesWhen: pf.AppliesWhen, Level: pf.Level, InFeeCodes: codeSet[pf.Code],
			// Rent-independent fields (AppliesHere needs a rent and stays false in the rules-only view).
			OperatorInput: domain.CalcKind(pf.DefaultKind) == domain.CalcKindOperatorInput,
			Quantity:      pf.DefaultQuantity,
		}
		switch {
		case !r.InFeeCodes:
			r.Reason = "not selected in fee_codes"
		case r.OperatorInput:
			r.Reason = "operator-input fee (added per lease, not auto-composed)"
		default:
			r.Reason = "selected; supply a sample rent to evaluate applies_when and compute the amount"
		}
		feeRules = append(feeRules, r)
	}
	return &FirstInvoicePreview{
		BillingRole: string(role), Scope: "sample",
		LeaseType: leaseType, CompositionChoice: compositionChoice, RulesOnly: true,
		Currency: currency, DepositMonths: profile.DepositMonths, PrepaidMonths: profile.PrepaidMonths,
		ProfileRules: buildProfileRules(profile),
		FeeRules:     feeRules,
	}
}

// appliesWhenMatches reports whether a fee's applies_when predicate matches ctx (true when absent).
func appliesWhenMatches(raw json.RawMessage, ctx customizations.PredicateContext) bool {
	if len(raw) == 0 {
		return true
	}
	var pred customizations.Predicate
	if json.Unmarshal(raw, &pred) != nil {
		return false
	}
	return pred.Matches(ctx)
}

func buildProfileRules(p PreviewProfileInput) []PreviewProfileField {
	lvl := func(name string) string {
		if p.Provenance != nil {
			if l, ok := p.Provenance[name]; ok {
				return l
			}
		}
		return string(customizations.LayerPlatform)
	}
	fields := []PreviewProfileField{
		{Name: "billing_basis", Value: p.Basis, Level: lvl("billing_basis")},
		{Name: "frequency", Value: p.Frequency, Level: lvl("frequency")},
		{Name: "due_day", Value: p.DueDay, Level: lvl("due_day")},
		{Name: "day_overflow_policy", Value: p.DayOverflow, Level: lvl("day_overflow_policy")},
		{Name: "security_deposit_months", Value: p.DepositMonths, Level: lvl("security_deposit_months")},
		{Name: "advance_rent_months", Value: p.PrepaidMonths, Level: lvl("advance_rent_months")},
	}
	if p.GraceDays != nil {
		fields = append(fields, PreviewProfileField{Name: "grace_period_days", Value: *p.GraceDays, Level: lvl("grace_period_days")})
	}
	if p.LeadTimeDays != nil {
		fields = append(fields, PreviewProfileField{Name: "lead_time_days", Value: *p.LeadTimeDays, Level: lvl("lead_time_days")})
	}
	return fields
}

// feeCodeSelection returns the catalog fee codes selected for the composition. For the FIRST invoice an
// empty fee_codes list selects every catalog fee (each still gated by its applies_when), matching the live
// first-invoice composer (composeFees); other roles (renewal) select only the listed codes.
func feeCodeSelection(feeCodes []string, catalog []PreviewFee, role domain.BillingRole) map[string]bool {
	set := make(map[string]bool, len(catalog))
	if len(feeCodes) == 0 && role == domain.BillingRoleFirst {
		for _, pf := range catalog {
			set[pf.Code] = true
		}
		return set
	}
	for _, c := range feeCodes {
		set[c] = true
	}
	return set
}
