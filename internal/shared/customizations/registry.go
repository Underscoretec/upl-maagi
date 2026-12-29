package customizations

// registry.go — config reorg axis B1 / "config schema & versioning" Phase 1
// (docs/proposals/customizations/13-config-schema-versioning.md).
//
// The typed knob registry: the single, code-defined catalog of every
// resolver-managed configuration knob — its type, default, validation,
// business group, blast-radius ("impact"), secrecy, and who may change it.
// It supersedes the group-only `knobGroups` map (now derived from here) and is
// the write-time validator + the source a schema-driven Settings UI renders from.
//
// A knob is declared here once, next to the resolver that reads it. Adding a
// knob is a code change reviewed in a PR alongside its consumer — this is how we
// prevent schema/reader drift (the #1 config failure mode). The registry does
// NOT replace the per-domain Merge funcs in resolver.go; it describes knobs,
// Resolve[T] still merges them.

import (
	"encoding/json"
	"fmt"
)

// KnobType is the value type of a configuration knob, used for validation and
// for picking the right input control in a schema-driven UI.
type KnobType string

const (
	KnobBool   KnobType = "bool"
	KnobInt    KnobType = "int"
	KnobFloat  KnobType = "float"
	KnobString KnobType = "string"
	KnobEnum   KnobType = "enum" // a string constrained to Enum
	KnobJSON   KnobType = "json" // structured value (composite VO / array)
)

// Role gates who may change a knob. Mirrors the two admin personas; a knob with
// a country-wide blast radius requires the platform admin.
type Role string

const (
	RoleAgencyAdmin   Role = "agency_admin"
	RolePlatformAdmin Role = "platform_admin"
)

// ConfigDef declares one configuration knob. Zero-value fields are optional
// (Enum only for KnobEnum; Min/Max only for KnobInt/KnobFloat; etc.).
type ConfigDef struct {
	// Key is the canonical knob name — the Spec.Name / settings JSON key.
	// Composite VOs use a dotted path (e.g. "payment_profile.due_day").
	Key   string
	Type  KnobType
	Group Group

	// Description is shown in the Settings UI; Impact is the blast-radius note
	// surfaced in the editor + rollback dialog.
	Description string
	Impact      string

	// Default is the L0 platform default (documentational mirror of the Go
	// defaults in DefaultPaymentProfile() etc. — unifying those to read from
	// here is a follow-up; until then keep them in sync).
	Default any

	Enum     []string // allowed values for KnobEnum
	Min, Max *float64 // inclusive bounds for KnobInt/KnobFloat
	Secret   bool     // redact on read (write-only)
	MinRole  Role     // who may change it (default RoleAgencyAdmin)

	// Composite marks a knob whose value is a structured collection/object managed by a
	// dedicated typed endpoint with its own business validation (fee catalog, payment
	// methods, move-inspection template, control-center close). It is cataloged here for
	// the schema UI + /config/effective provenance + scope governance, but the generic
	// PATCH /config write REJECTS it (registry structural validation alone would bypass
	// the endpoint's business validation). Simple KnobJSON knobs (e.g. generation
	// schedules) are NOT composite and stay writable via PATCH /config.
	Composite bool
}

// f returns a *float64 for Min/Max bounds.
func f(v float64) *float64 { return &v }

// registry is the declared knob catalog. Extended one entry at a time as knobs
// migrate onto Resolve[T] (axis A1) — keep it in sync with
// docs/proposals/customizations/09-config-inventory-by-level.md.
var registry = []ConfigDef{
	{
		Key:         "statements.owner.attribution_basis",
		Type:        KnobEnum,
		Group:       GroupFinancial,
		Description: "How a renter payment is attributed to owner statements.",
		Impact:      "Changes owner-statement figures for new attributions in this tenant.",
		Default:     "clearance",
		Enum:        []string{"clearance", "deposit"},
		MinRole:     RoleAgencyAdmin,
	},
	{
		Key:         "billing.invoice.tax_line_mode",
		Type:        KnobEnum,
		Group:       GroupFinancial,
		Description: "Whether invoices/avis render a tax line: auto (only when tax ≠ 0), hidden (never), always.",
		Impact:      "Shows/hides the Tax row + Tax-Rate column on invoices, the avis, and the PDF. 'hidden' suits jurisdictions with no invoice tax (e.g. Côte d'Ivoire).",
		Default:     "auto",
		Enum:        []string{"auto", "hidden", "always"},
		MinRole:     RoleAgencyAdmin,
	},
	{
		Key:         "statements.renter.generation_schedule",
		Type:        KnobJSON,
		Group:       GroupFinancial,
		Description: "When renter invoices + statements are generated (absolute day or relative lead time).",
		Impact:      "Shifts the renter billing run for new periods.",
		Default:     json.RawMessage(`{"mode":"absolute","absolute_day":25}`),
		MinRole:     RoleAgencyAdmin,
	},
	{
		Key:         "statements.owner.generation_schedule",
		Type:        KnobJSON,
		Group:       GroupFinancial,
		Description: "When owner statements are generated (absolute day or relative lead time).",
		Impact:      "Shifts the owner-statement run for new periods.",
		Default:     json.RawMessage(`{"mode":"absolute","absolute_day":28}`),
		MinRole:     RoleAgencyAdmin,
	}, {
		Key:         "statements.owner.review_rules",
		Type:        KnobJSON,
		Group:       GroupFinancial,
		Description: "Which generated owner statements wait for review; the others are finalized as ready to send.",
		Impact:      "Changes how many statements staff review before sending; sending stays manual.",
		Default:     json.RawMessage(`{"owner_owes_agency":true,"net_change_percent":30,"held_or_adjusted":true,"no_rent":false,"always":false}`),
		MinRole:     RoleAgencyAdmin,
	},

	// ── First-invoice / lease-defaults payment profile (the knobs the Settings
	//    Finance & Payments editors edit; resolved via LeaseSettingsResolver,
	//    L0 → L1 country pack → L2 tenant → L3 lease). ──
	{
		// ── Approvals ── agency-owner sign-off on terms that differ from the agency defaults
		Key: "approvals.lease_terms.mode", Type: KnobEnum, Group: GroupApprovals,
		Description: "When a proforma (or direct lease) needs agency-owner approval: any_change = its terms differ from the agency defaults; off = never.",
		Impact:      "Applies to proformas accepted from now on.",
		Default:     "any_change", Enum: []string{"any_change", "off"}, MinRole: RoleAgencyAdmin,
	},
	{
		// ── Leasing ── how long a proforma sent to a prospect holds the unit
		Key: "leasing.proforma_validity_days", Type: KnobInt, Group: GroupOperations,
		Description: "Days a proforma sent to a prospect stays valid. When it lapses without agreement, the proforma expires and the unit is released.",
		Impact:      "Applies to proformas sent from now on; the agent can still extend one.",
		Default:     15, Min: f(1), Max: f(90), MinRole: RoleAgencyAdmin,
	},
	{
		// ── Billing ── the month the agency started billing in MAAGI (go-live)
		Key: "billing.go_live_month", Type: KnobString, Group: GroupFinancial,
		Description: "The first month MAAGI bills renters (YYYY-MM), for an agency that moved from another system, or \"hold\" while its import is being validated. No invoice is issued automatically for a period starting before the month, and none at all on hold. Set by the legacy import, not in the agency's Settings.",
		Impact:      "Applies to invoices generated from now on.",
		Default:     "", MinRole: RoleAgencyAdmin,
	},
	{
		// ── Tax ── what the agency charges owners to declare their property taxes
		Key: "tax.declaration_fee.policy", Type: KnobEnum, Group: GroupFinancial,
		Description: "How the agency charges owners its property tax declaration fee: the full legal scale, the scale less a percentage, or nothing. The legal scale is a cap: an agency can charge less, never more.",
		Impact:      "Applies to fee previews and the forgone fees report from now on; an owner can have their own setting.",
		Default:     "scale", Enum: []string{"scale", "discount", "waived"}, MinRole: RoleAgencyAdmin,
	},
	{
		// ── Tax ── the agency's own reminders and targets around the declaration cycle (never a legal deadline)
		Key: "tax.declaration.reminder_days", Type: KnobJSON, Group: GroupFinancial,
		Description: "How many days before a declaration deadline or internal target the agency is reminded (a list of days, for example 30, 15, 7 and 1).",
		Impact:      "Applies to reminders scheduled from now on. Legal deadlines do not change.",
		Default:     json.RawMessage(`[30,15,7,1]`), MinRole: RoleAgencyAdmin,
	},
	{
		Key: "tax.supplementary_declaration.internal_days", Type: KnobInt, Group: GroupFinancial,
		Description: "Days the agency gives itself to review a change that may need a supplementary property tax declaration. It is an internal target, not a legal deadline.",
		Impact:      "Applies to review tasks created from now on.",
		Default:     30, Min: f(1), Max: f(365), MinRole: RoleAgencyAdmin,
	},
	{
		Key: "tax.declaration.internal_target_overrides", Type: KnobJSON, Group: GroupFinancial,
		Description: "The agency's own dates for the declaration cycle (review, preparation, approval and filing), replacing the country's defaults. Keys look like individual.review or legal_entity.filing; a value is a month and day (MM-DD) or a number of days before the legal deadline.",
		Impact:      "Applies to tasks planned from now on. Legal deadlines do not change.",
		Default:     json.RawMessage(`{}`), MinRole: RoleAgencyAdmin,
	},
	{
		// ── Tax ── reading DGI receipts from their QR code
		Key: "tax.receipts.dgi_lookup", Type: KnobBool, Group: GroupFinancial,
		Description: "Read a DGI receipt from the tax authority's website when its QR code is scanned, to fill in the receipt and check it. Only the QR link is sent to the authority.",
		Impact:      "Applies to receipts recorded from now on, in countries where reading receipts is available. Receipts can always be typed by hand.",
		Default:     true, MinRole: RoleAgencyAdmin,
	},
	{
		Key: "tax.declaration_fee.discount_percent", Type: KnobInt, Group: GroupFinancial,
		Description: "Percentage taken off the legal declaration fee scale when the policy is a discount (0 to 100).",
		Impact:      "Used only when the declaration fee policy is a discount.",
		Default:     0, Min: f(0), Max: f(100), MinRole: RoleAgencyAdmin,
	},
	{
		// ── Leasing ── who holds a new lease's security deposit
		Key: "leasing.deposit_custody_default", Type: KnobEnum, Group: GroupOperations,
		Description: "Who holds the security deposit of a new lease: the agency (in trust) or the owner (the agency passes it on). A lease can still say otherwise.",
		Impact:      "Applies to leases created from now on, including imported ones.",
		Default:     "held_by_agency", Enum: []string{"held_by_agency", "held_by_owner"}, MinRole: RoleAgencyAdmin,
	},
	{
		Key: "billing.payment_schedule.billing_basis", Type: KnobEnum, Group: GroupFinancial,
		Description: "Charge rent before (advance) or after (arrears) the period.",
		Impact:      "Applies to new leases without an override.",
		Default:     "advance", Enum: []string{"advance", "arrears"}, MinRole: RoleAgencyAdmin,
	},
	{
		Key: "billing.payment_schedule.frequency", Type: KnobEnum, Group: GroupFinancial,
		Description: "Billing frequency for new leases.",
		Impact:      "Applies to new leases without an override.",
		Default:     "monthly",
		Enum:        []string{"monthly", "bimonthly", "quarterly", "quadrimonthly", "semi_annually", "annually"},
		MinRole:     RoleAgencyAdmin,
	},
	{
		Key: "billing.payment_schedule.due_day", Type: KnobInt, Group: GroupFinancial,
		Description: "Day of the month the recurring rent is due (1–31).",
		Impact:      "Applies to new leases without an override.",
		Default:     1, Min: f(1), Max: f(31), MinRole: RoleAgencyAdmin,
	},
	{
		Key: "billing.payment_schedule.day_overflow_policy", Type: KnobEnum, Group: GroupFinancial,
		Description: "How a due day past the month's length is handled.",
		Impact:      "Applies to new leases without an override.",
		Default:     "clamp", Enum: []string{"clamp", "next_month"}, MinRole: RoleAgencyAdmin,
	},
	{
		Key: "billing.payment_schedule.grace_period_days", Type: KnobInt, Group: GroupFinancial,
		Description: "Days after the due day before a payment is flagged late.",
		Impact:      "Applies to new leases without an override.",
		Default:     0, Min: f(0), Max: f(31), MinRole: RoleAgencyAdmin,
	},
	{
		// Previously only an alias target with no ConfigDef (config-schema-consolidation.md gap #5).
		// Mirrors rentalDomain.DefaultPaymentProfile().LeadTimeDays floor (DefaultLeadTimeDays=14).
		Key: "billing.payment_schedule.lead_time_days", Type: KnobInt, Group: GroupFinancial,
		Description: "Days before the due date to generate the invoice (0 = on the due date).",
		Impact:      "Applies to new leases without an override.",
		Default:     14, Min: f(0), Max: f(90), MinRole: RoleAgencyAdmin,
	},
	{
		Key: "billing.first_payment.security_deposit_months", Type: KnobInt, Group: GroupFinancial,
		Description: "Security deposit, in months of rent, on the first invoice.",
		Impact:      "Applies to new leases without an override.",
		// Mirrors rentalDomain.DefaultPaymentProfile().FirstPayment.DepositMonths (2).
		Default: 2, Min: f(0), Max: f(12), MinRole: RoleAgencyAdmin,
	},
	{
		Key: "billing.first_payment.advance_rent_months", Type: KnobInt, Group: GroupFinancial,
		Description: "Advance rent months collected on the first invoice (blank = cadence period).",
		Impact:      "Applies to new leases without an override.",
		Default:     0, Min: f(0), Max: f(12), MinRole: RoleAgencyAdmin,
	},
	{
		Key: "billing.first_payment.additional_charge_codes", Type: KnobJSON, Group: GroupFinancial,
		Description: "Fee codes applied to the first invoice (full-replacement selection from the catalog).",
		Impact:      "Applies to new leases without an override.",
		Default:     json.RawMessage(`[]`), MinRole: RoleAgencyAdmin,
	},
	{
		Key: "billing.first_payment.line_order", Type: KnobJSON, Group: GroupFinancial,
		Description: "Order of the lines on the proforma and first invoice, by line code (e.g. security_deposit, prepaid_rent, agency_fee). Unlisted lines follow in the default order; custom fees and discounts always come last.",
		Impact:      "Changes the line order of proformas and first invoices generated from now on.",
		Default:     json.RawMessage(`[]`), MinRole: RoleAgencyAdmin,
	},

	// ── Renewal composition (billing.renewal.*) ──
	// The renewal invoice differs from the first: typically NO re-collected deposit and a different
	// (usually smaller) fee set — no onboarding fees already paid at inception, maybe a renewal fee.
	// Composed from the same fee_catalog, billing_role=renewal. Overridable at L1 (jurisdiction) and L2
	// (tenant); the scope also allows L3 (a lease's own renewal terms) for when the entity layer lands.
	{
		Key: "billing.renewal.recollect_deposit", Type: KnobBool, Group: GroupFinancial,
		Description: "Whether a renewal invoice re-collects the security deposit (usually false — the deposit carries over).",
		Impact:      "Applies to renewals of leases without an override.",
		Default:     false, MinRole: RoleAgencyAdmin,
	},
	{
		Key: "billing.renewal.advance_rent_months", Type: KnobInt, Group: GroupFinancial,
		Description: "Advance rent months billed on a renewal invoice (0 = rely on normal recurring billing).",
		Impact:      "Applies to renewals of leases without an override.",
		Default:     0, Min: f(0), Max: f(12), MinRole: RoleAgencyAdmin,
	},
	{
		Key: "billing.renewal.fee_codes", Type: KnobJSON, Group: GroupFinancial,
		Description: "Fee codes applied to a renewal invoice (full-replacement selection from the catalog, e.g. a renewal fee).",
		Impact:      "Applies to renewals of leases without an override.",
		Default:     json.RawMessage(`[]`), MinRole: RoleAgencyAdmin,
	},

	// ── Renter payment policy (tenant settings.renter_payment) ──
	{
		Key: "payments.collection.allow_partial_payments", Type: KnobBool, Group: GroupFinancial,
		Description: "Allow renters to pay less than the full amount due.",
		Impact:      "Affects how renter payments are accepted + allocated.",
		Default:     false, MinRole: RoleAgencyAdmin,
	},
	{
		Key: "payments.collection.allow_overpayments", Type: KnobBool, Group: GroupFinancial,
		Description: "Allow renters to pay more than the amount due (credit the surplus).",
		Impact:      "Surplus is recorded as renter credit.",
		Default:     false, MinRole: RoleAgencyAdmin,
	},

	// ── Payment links (a renter pays without signing in, from a link) ──
	{
		Key: "payments.links.auto_send_with_notice", Type: KnobBool, Group: GroupFinancial,
		Description: "Send the renter a payment link with every rent notice.",
		Impact:      "Applies to rent notices issued from now on; the agency can always send a link by hand.",
		Default:     true, MinRole: RoleAgencyAdmin,
	},
	{
		Key: "payments.links.channel", Type: KnobEnum, Group: GroupFinancial,
		Description: "Channel tried first for payment links sent with rent notices; the others are tried when the renter cannot be reached on it.",
		Impact:      "Applies to links sent from now on.",
		Default:     "whatsapp", Enum: []string{"whatsapp", "sms", "email"}, MinRole: RoleAgencyAdmin,
	},
	{
		Key: "payments.links.manual_validity_hours", Type: KnobInt, Group: GroupFinancial,
		Description: "Hours a payment link sent by hand stays valid. Links sent with a rent notice stay valid until the end of its grace period.",
		Impact:      "Applies to links sent from now on.",
		Default:     72, Min: f(24), Max: f(336), MinRole: RoleAgencyAdmin,
	},

	// ── Regional / operations (tenant settings.*) ──
	{
		Key: "localization.default_currency", Type: KnobString, Group: GroupFinancial,
		Description: "Default currency (ISO 4217) for this agency.",
		Impact:      "Display + new-record currency; does not reprice existing records.",
		Default:     "", MinRole: RoleAgencyAdmin,
	},
	{
		Key: "localization.default_dial_code", Type: KnobString, Group: GroupOperations,
		Description: "Default phone dial code (E.164, e.g. +225) for numbers typed without one.",
		Impact:      "Pre-selects the country in phone fields and on sign-in; numbers already saved keep their own.",
		Default:     "", MinRole: RolePlatformAdmin,
	},
	{
		Key: "localization.preferred_phone_countries", Type: KnobJSON, Group: GroupOperations,
		Description: "Countries listed first in the phone country picker (ISO 3166 codes, e.g. [\"CI\",\"SN\",\"FR\"]).",
		Impact:      "Only the order of the picker changes; every country stays available.",
		Default:     []string{}, MinRole: RolePlatformAdmin,
	},
	{
		Key: "localization.default_timezone", Type: KnobString, Group: GroupOperations,
		Description: "Agency time zone (IANA name, e.g. Africa/Abidjan).",
		Impact:      "Affects how dates/times are presented.",
		Default:     "UTC", MinRole: RoleAgencyAdmin,
	},
	{
		// ── Localization ── whether people are named with their title (M., Mme…)
		Key: "localization.party_titles", Type: KnobBool, Group: GroupBranding,
		Description: "Name renters, owners and prospects with their title (M., Mme…) on screens, documents and messages.",
		Impact:      "Screens change at once; documents generated from now on. Documents already generated keep their content.",
		Default:     true, MinRole: RoleAgencyAdmin,
	},
	{
		Key: "localization.primary_language", Type: KnobEnum, Group: GroupBranding,
		Description: "Primary UI language for this agency.",
		Impact:      "Default language for new users + outbound documents.",
		Default:     "en", Enum: []string{"en", "fr"}, MinRole: RoleAgencyAdmin,
	},
	{
		Key: "localization.supported_languages", Type: KnobJSON, Group: GroupBranding,
		Description: "Languages this agency supports (ISO codes).",
		Impact:      "Controls the language options offered to users.",
		Default:     json.RawMessage(`["en","fr"]`), MinRole: RoleAgencyAdmin,
	},

	// ── Identity & access (tenant settings.*) ──
	{
		Key: "identity.allow_self_registration", Type: KnobBool, Group: GroupIdentityAccess,
		Description: "Allow public self-registration of new users for this agency.",
		Impact:      "When on, users can sign themselves up without an invite.",
		Default:     false, MinRole: RoleAgencyAdmin,
	},
	{
		Key: "identity.default_user_role", Type: KnobString, Group: GroupIdentityAccess,
		Description: "Role assigned to newly created users by default.",
		Impact:      "New users inherit this role's permissions until changed.",
		Default:     "agent", MinRole: RoleAgencyAdmin,
	},
	{
		Key: "limits.users.max_count", Type: KnobInt, Group: GroupIdentityAccess,
		Description: "Maximum number of users (subscription limit).",
		Impact:      "Blocks new user creation beyond the limit.",
		Default:     0, Min: f(0), MinRole: RolePlatformAdmin,
	},

	// ── Legal / regulatory (tenant settings.regulatory_profile) ──
	{
		Key: "compliance.regulatory_profile", Type: KnobString, Group: GroupLegalRegulatory,
		Description: "The country/regulatory pack (L1) this agency resolves against.",
		Impact:      "High blast radius — changes every inherited country default for the tenant.",
		Default:     "", MinRole: RolePlatformAdmin,
	},
	// ── Documents — renter-facing document culture (CFG.3 composite #1). Jurisdictional
	//    (L0 default + L1 pack); NO tenant (L2) write path exists, so it is register-only
	//    for catalog/scope visibility. The resolver (RenterDocumentCultureResolver) still
	//    reads L0→L1→L2, but nothing writes the L2 field; the dead struct field drops at 3c.
	{
		Key: "documents.renter.default_locale", Type: KnobEnum, Group: GroupLegalRegulatory,
		Description: "Default renter-facing document mode: notice_first (avis before invoice) or invoice_first.",
		Impact:      "Country-adaptive forms contract; jurisdictional (L1). No per-tenant override today.",
		Default:     "notice_first", Enum: []string{"notice_first", "invoice_first"}, MinRole: RolePlatformAdmin,
	},
	// ── Documents — what the agency's documents print about the agency. Read by the
	//    documents' agency details (cmd/api/bootstrap/modules/agency_document_details.go);
	//    the templates already skip a block whose data is empty. ──
	{
		Key: "documents.print.legal_line", Type: KnobBool, Group: GroupBranding,
		Description: "Print the agency's legal details (legal form, capital, registration and tax numbers, licence) in document footers.",
		Impact:      "Applies to documents generated from now on; documents already generated keep their content.",
		Default:     true, MinRole: RoleAgencyAdmin,
	},
	{
		Key: "documents.print.payment_details", Type: KnobBool, Group: GroupBranding,
		Description: "Print how to pay (the agency's collection accounts and the payment reference) on rent notices, invoices and pro formas.",
		Impact:      "Applies to documents generated from now on; documents already generated keep their content.",
		Default:     true, MinRole: RoleAgencyAdmin,
	},
	// ── Accounting — month-end period-close checklist policy (CFG.3 composite #6).
	//    Composite {enabled, task_keys}; L2 over an in-code default (enabled=true, all
	//    standard tasks). Managed by the dedicated PATCH /tenants/current/control-center-close
	//    endpoint (rejected on generic PATCH /config — Composite). ──
	{
		Key: "accounting.period_close.policy", Type: KnobJSON, Group: GroupOperations,
		Description: "Month-end close checklist policy: enabled + the task_keys subset (empty = all standard tasks).",
		Impact:      "Enables/disables the Control Center month-end-close block and which tasks it lists.",
		Default:     json.RawMessage(`{}`), Composite: true, MinRole: RoleAgencyAdmin,
	},
	// ── Disbursements — per-tenant override of the owner-disbursement funds-clearance gate
	//    (CFG.3 #5). Tri-state: a stored true/false overrides the global env flag
	//    (DISBURSEMENT_CLEARANCE_GATE_ENABLED); no store row = inherit it. Platform-admin
	//    managed via PATCH /tenants/:id/feature-flags (so the generic PATCH /config rejects
	//    it on MinRole). The registry Default is a documentational floor only — the live L0
	//    value is the env flag. ──
	{
		Key: "disbursements.require_funds_clearance", Type: KnobBool, Group: GroupFinancial,
		Description: "Require owner funds to be cleared before an owner disbursement (per-tenant override of the global gate).",
		Impact:      "When ON, owner payouts are gated against cleared funds; inherits the platform flag when unset.",
		Default:     false, MinRole: RolePlatformAdmin,
	},
	// ── Workflows — the per-tenant Temporal.io dispatch kill switch (CFG.3c-prep: home the blob-only
	//    temporal_enabled onto config.tenant_settings). Opt-OUT: default true; a stored false disables
	//    Temporal dispatch for the tenant (legacy fire-and-forget handlers stay authoritative). Platform-admin
	//    managed via PATCH /tenants/:id/feature-flags (so the generic PATCH /config rejects it on MinRole). ──
	{
		Key: "workflows.temporal.enabled", Type: KnobBool, Group: GroupOperations,
		Description: "Per-tenant Temporal.io workflow dispatch toggle (opt-out; default on).",
		Impact:      "When off, the tenant uses the legacy fire-and-forget handlers instead of Temporal workflows.",
		Default:     true, MinRole: RolePlatformAdmin,
	},
	// ── Workflows — per-tenant workflow stage-toggle overrides (CFG.3c-prep: home the blob-only
	//    Settings.Workflows map). Composite (workflow-type → enabled-stages); L0 empty + L2. Managed by the
	//    dedicated workflow-settings provider (generic PATCH /config rejects it — Composite). An empty map =
	//    inherit, so the write path does NOT echo-suppress. ──
	{
		Key: "workflows.stage_overrides", Type: KnobJSON, Group: GroupOperations,
		Description: "Per-tenant workflow stage toggles (per workflow type), merged over the workflow defaults.",
		Impact:      "Enables/disables optional workflow stages for this tenant's orchestrated workflows.",
		Default:     json.RawMessage(`{}`), Composite: true, MinRole: RoleAgencyAdmin,
	},
	// ── Features — per-tenant feature-flag map (CFG.3c-prep: home the blob-only Settings.Features).
	//    Composite (flag → bool); plan-derived, set at tenant creation. L0 default empty (the starter plan
	//    carries none; a plan's extras are the per-tenant L2 value). NOT a server-side gate — real feature
	//    gating is plan_modules; this homing keeps the map decomposable + in the tenant settings view after
	//    the blob drop (3c). ──
	{
		Key: "features.flags", Type: KnobJSON, Group: GroupOperations,
		Description: "Per-tenant feature-flag map (plan-derived; surfaced in the tenant settings view).",
		Impact:      "Advertises a tenant's plan features; server-side access gating is via plan modules.",
		Default:     json.RawMessage(`{}`), Composite: true, MinRole: RolePlatformAdmin,
	},
	// ── Inspections — the tenant's move-in/out inspection-template override (CFG.3 composite #2).
	//    One variant-agnostic override merged (per-section) over the furnished/unfurnished L0
	//    defaults (keys inspections.move_in.templates.{furnished,unfurnished}) + the L1 pack.
	//    An empty override = inherit (the resolver skips it), so the write path does NOT
	//    echo-suppress. Managed by the dedicated move-events endpoint. ──
	{
		Key: "inspections.move_in.templates", Type: KnobJSON, Group: GroupOperations,
		Description: "Tenant override of the move-in/out inspection template (sections replace the inherited default).",
		Impact:      "Changes the inspection checklist (rooms/items/condition scale/meters) for new move inspections.",
		Default:     json.RawMessage(`{}`), Composite: true, MinRole: RoleAgencyAdmin,
	},
	// ── Billing — the tenant fee catalog (CFG.5c+3c: home the blob-only lease_defaults.fee_catalog).
	//    The L2 tenant override of the fee catalog (FeeCatalogResolver's L2), merged by code over the
	//    L0 default + L1 country pack. Composite — managed by the dedicated lease-defaults/catalog
	//    endpoint (generic PATCH /config rejects it). The registry Default is a documentational floor
	//    only (empty); the live L0 is domain.DefaultFeeCatalog() via the resolver. An empty override =
	//    inherit (resolver skips len 0), so the write path does NOT echo-suppress a real catalog. ──
	{
		Key: "billing.fee_catalog", Type: KnobJSON, Group: GroupFinancial,
		Description: "Tenant fee catalog override (per-code fee definitions), merged by code over the country pack + platform default.",
		Impact:      "Changes which fees are available + their amounts/labels for new leases in this tenant.",
		Default:     json.RawMessage(`[]`), Composite: true, MinRole: RoleAgencyAdmin,
	},
	// ── Billing — restoration charge schedule / barème (CFG.3 composite #3). L0 empty +
	//    L1 country-pack barème + L2 tenant override, merged by code. An empty override =
	//    inherit (resolver skips len 0), so the write path does NOT echo-suppress. Managed
	//    by the dedicated move-settlement endpoint. ──
	{
		Key: "billing.charge_schedule", Type: KnobJSON, Group: GroupFinancial,
		Description: "Restoration/standard charge schedule (barème): per-code default amounts, merged by code over the country pack.",
		Impact:      "Changes the standard charge amounts offered at move-out settlement.",
		Default:     json.RawMessage(`[]`), Composite: true, MinRole: RoleAgencyAdmin,
	},
	// ── Payments — the tenant's payment-method catalog override (CFG.3 composite #4). L0
	//    region-filtered defaults + L1 country pack + L2 tenant override, merged by code. An
	//    empty override = inherit (resolver skips len 0), so the write path does NOT
	//    echo-suppress. Managed by the dedicated payment-method-catalog endpoint. ──
	{
		Key: "payments.methods.available", Type: KnobJSON, Group: GroupFinancial,
		Description: "Tenant payment-method catalog override (per-method enable/label/order), merged by code over the pack.",
		Impact:      "Changes which payment methods are offered + their labels/order for this tenant.",
		Default:     json.RawMessage(`[]`), Composite: true, MinRole: RoleAgencyAdmin,
	},
}

// defsByKey indexes the registry for O(1) lookup; built once at init.
var defsByKey = func() map[string]ConfigDef {
	m := make(map[string]ConfigDef, len(registry))
	for _, d := range registry {
		m[d.Key] = d
	}
	return m
}()

// Registry returns a copy of the declared knob catalog (defensive — callers
// must not mutate the canonical slice).
func Registry() []ConfigDef {
	out := make([]ConfigDef, len(registry))
	copy(out, registry)
	return out
}

// Def returns the ConfigDef for a key and whether it is declared. A legacy key is
// normalized to its canonical namespaced name first (CFG.1.5), so callers passing an
// old key (e.g. an un-upgraded FE) still resolve.
func Def(key string) (ConfigDef, bool) {
	d, ok := defsByKey[CanonicalKey(key)]
	return d, ok
}

// EffectiveMinRole returns the role required to change the knob, defaulting to
// agency admin when unset.
func (d ConfigDef) EffectiveMinRole() Role {
	if d.MinRole == "" {
		return RoleAgencyAdmin
	}
	return d.MinRole
}

// ValidateJSON checks that a raw JSON value satisfies this knob's type and
// constraints (enum membership, numeric range). KnobJSON accepts any
// well-formed JSON (structural validation of composite VOs is the consumer's
// job). Returns nil when valid.
func (d ConfigDef) ValidateJSON(raw json.RawMessage) error {
	switch d.Type {
	case KnobBool:
		var b bool
		if err := json.Unmarshal(raw, &b); err != nil {
			return fmt.Errorf("config %q: expected bool: %w", d.Key, err)
		}
	case KnobString:
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return fmt.Errorf("config %q: expected string: %w", d.Key, err)
		}
	case KnobEnum:
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return fmt.Errorf("config %q: expected enum string: %w", d.Key, err)
		}
		if !contains(d.Enum, s) {
			return fmt.Errorf("config %q: %q is not one of %v", d.Key, s, d.Enum)
		}
	case KnobInt:
		var n float64 // JSON numbers decode to float64; enforce integrality
		if err := json.Unmarshal(raw, &n); err != nil {
			return fmt.Errorf("config %q: expected int: %w", d.Key, err)
		}
		if n != float64(int64(n)) {
			return fmt.Errorf("config %q: %v is not an integer", d.Key, n)
		}
		if err := d.checkRange(n); err != nil {
			return err
		}
	case KnobFloat:
		var n float64
		if err := json.Unmarshal(raw, &n); err != nil {
			return fmt.Errorf("config %q: expected number: %w", d.Key, err)
		}
		if err := d.checkRange(n); err != nil {
			return err
		}
	case KnobJSON:
		if !json.Valid(raw) {
			return fmt.Errorf("config %q: malformed JSON", d.Key)
		}
	default:
		return fmt.Errorf("config %q: unknown knob type %q", d.Key, d.Type)
	}
	return nil
}

func (d ConfigDef) checkRange(n float64) error {
	if d.Min != nil && n < *d.Min {
		return fmt.Errorf("config %q: %v is below minimum %v", d.Key, n, *d.Min)
	}
	if d.Max != nil && n > *d.Max {
		return fmt.Errorf("config %q: %v is above maximum %v", d.Key, n, *d.Max)
	}
	return nil
}

// ValidateJSON validates a raw value against the registered knob; it is the
// write-path entry point. Returns an error for an unknown key (reject-unknown
// governance) or an invalid value.
func ValidateJSON(key string, raw json.RawMessage) error {
	d, ok := Def(key)
	if !ok {
		return fmt.Errorf("unknown config key %q", key)
	}
	return d.ValidateJSON(raw)
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}
