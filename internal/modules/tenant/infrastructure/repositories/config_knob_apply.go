package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedcfgdb "maagi/internal/shared/infrastructure/sqlc/sharedcfg/gen"
	"maagi/internal/shared/scheduling"
)

// overlayTenantConfigOnTx reads the tenant's L2 overrides from config.tenant_settings
// (the CFG.3 kv store) on the given tx and overlays each one onto settings via
// applyKnobToSettings — the SAME canonical-key → field mapper the write path uses, so
// a stored override deterministically wins over the blob value. An absent row (the
// common case during the CFG.3a window) is a no-op. Reusing applyKnobToSettings keeps
// the key→field mapping single-sourced (one of the three places the 3-place drift is
// being collapsed into).
func overlayTenantConfigOnTx(ctx context.Context, tx pgx.Tx, tenantID domain.ID, settings *tenantDomain.TenantSettings) error {
	row, err := sharedcfgdb.New(tx).GetTenantConfig(ctx, idToPgUUID(tenantID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // no L2 overrides — blob stands
	}
	if err != nil {
		return err
	}
	if len(row.Overrides) == 0 {
		return nil
	}
	overrides := map[string]json.RawMessage{}
	if err := json.Unmarshal(row.Overrides, &overrides); err != nil {
		return err
	}
	for key, raw := range overrides {
		applyKnobToSettings(settings, key, raw)
	}
	return nil
}

// ApplyConfigKnobs applies one or more validated knob changes to the tenant's
// settings in a single versioned transaction — the backing write for the generic
// PATCH /config (single or batch). A whole batch is one tx and ONE version
// snapshot (funnels through mutateSettings). label is the default version reason
// (overridden by any ctx change reason); changed_by comes from the ctx.
//
// The key → settings-field mapping lives here (the repository layer) rather than
// in the HTTP handler so that resolver-managed fields (attribution mode,
// generation schedules) are only touched in the domain/repository layers — see
// internal/architecture/config_resolver_contract_test.go. Values are already
// validated against the registry by the caller, so decode errors are treated as
// no-ops (they cannot occur post-validation).
func (r *SqlcTenantRepository) ApplyConfigKnobs(ctx context.Context, tenantID domain.ID, label string, items []tenantDomain.ConfigKnobWrite) error {
	// CFG.5c+3c: store-only — the organizations.settings blob is gone, so the write goes
	// straight to config.tenant_settings (which appends ONE version row for the batch).
	if r.l2Writer == nil {
		return fmt.Errorf("tenant config write requires the L2 store (tenant %s)", tenantID)
	}
	reason := label
	if rr := database.ChangeReasonFromContext(ctx); rr != "" {
		reason = rr
	}
	// Don't persist echoes (gap #18): a write whose value equals the L0 registry default is
	// converted to a CLEAR (null) so the store re-inherits instead of carrying a redundant
	// override. Conservative — compares against the L0 default only (over-storing never
	// loses data).
	writes := make([]customizations.ConfigKnobWrite, 0, len(items))
	for _, it := range items {
		v := it.Value
		if isEchoOfL0Default(it.Key, v) {
			v = json.RawMessage("null") // clear → re-inherit; MergeOverrides deletes the key
		}
		writes = append(writes, customizations.ConfigKnobWrite{Key: it.Key, Value: v})
	}
	return r.l2Writer.ApplyTenantOverrides(ctx, tenantID, userIDFromCtx(ctx), reason, writes)
}

// isEchoOfL0Default reports whether raw (a validated knob value) equals the key's L0
// registry default — i.e. storing it at L2 would be a redundant echo of the inherited
// platform default. Compares canonicalized JSON (both sides round-tripped through
// `any`) so field/key order and int/float spelling don't cause false negatives. A key
// with no ConfigDef, a nil default, or a JSON-null write is never an echo.
func isEchoOfL0Default(key string, raw json.RawMessage) bool {
	def, ok := customizations.Def(key)
	if !ok || def.Default == nil {
		return false
	}
	return canonicalJSONEqual(raw, def.Default)
}

// canonicalJSONEqual reports whether raw and the marshalled form of val are the same
// JSON value, independent of object key order and numeric spelling. false on any
// marshal/unmarshal error (treated as "not equal" — never suppress on uncertainty).
func canonicalJSONEqual(raw json.RawMessage, val any) bool {
	ac, ok := canonicalJSON(raw)
	if !ok {
		return false
	}
	valJSON, err := json.Marshal(val)
	if err != nil {
		return false
	}
	bc, ok := canonicalJSON(valJSON)
	if !ok {
		return false
	}
	return ac == bc
}

func canonicalJSON(raw json.RawMessage) (string, bool) {
	var v any
	if len(raw) == 0 || json.Unmarshal(raw, &v) != nil {
		return "", false
	}
	out, err := json.Marshal(v)
	if err != nil {
		return "", false
	}
	return string(out), true
}

// tenantSettingsOverrides emits the canonical-key overrides carried by a settings struct — the
// REVERSE of applyKnobToSettings — including only fields that actually override under
// the resolver's non-zero-wins / set-pointer semantics (mirroring GetConfigLayerSnapshot
// for scalars + the payment-profile family, exactly like the L3 backfill 20261029192501).
// limits.users.max_count is intentionally NOT emitted — it is L0-only (plan-derived),
// never an L2 override. Values are the raw JSON of each field.
func tenantSettingsOverrides(s *tenantDomain.TenantSettings) []customizations.ConfigKnobWrite {
	var out []customizations.ConfigKnobWrite
	add := func(key string, v any) {
		raw, err := json.Marshal(v)
		if err == nil {
			out = append(out, customizations.ConfigKnobWrite{Key: key, Value: raw})
		}
	}

	// Scalars (mirror GetConfigLayerSnapshot).
	if m := s.Accounting.OwnerStatementAttributionMode; m != "" {
		add("statements.owner.attribution_basis", m)
	}
	if sc := s.Generation.RenterGenerationSchedule; sc != nil && !sc.IsZero() {
		add("statements.renter.generation_schedule", *sc)
	}
	if sc := s.Generation.OwnerGenerationSchedule; sc != nil && !sc.IsZero() {
		add("statements.owner.generation_schedule", *sc)
	}
	if s.RenterPayment.AllowPartialPayments != nil {
		add("payments.collection.allow_partial_payments", *s.RenterPayment.AllowPartialPayments)
	}
	if s.RenterPayment.AllowOverpayment != nil {
		add("payments.collection.allow_overpayments", *s.RenterPayment.AllowOverpayment)
	}
	if s.Currency != "" {
		add("localization.default_currency", s.Currency)
	}
	if s.Timezone != "" {
		add("localization.default_timezone", s.Timezone)
	}
	if s.PrimaryLanguage != "" {
		add("localization.primary_language", s.PrimaryLanguage)
	}
	if len(s.SupportedLanguages) > 0 {
		add("localization.supported_languages", s.SupportedLanguages)
	}
	if s.AllowSelfRegistration {
		add("identity.allow_self_registration", true)
	}
	if s.DefaultUserRole != "" {
		add("identity.default_user_role", s.DefaultUserRole)
	}
	if s.RegulatoryProfile != "" {
		add("compliance.regulatory_profile", s.RegulatoryProfile)
	}
	// Composite #6 — control-center close policy (CFG.3): emit when the tenant set either field.
	if cc := s.ControlCenterClose; cc.Enabled != nil || len(cc.TaskKeys) > 0 {
		add("accounting.period_close.policy", cc)
	}
	// #5 — disbursement funds-clearance gate override (CFG.3): emit the explicit tri-state value when set.
	if g := s.DisbursementClearanceGateEnabled; g != nil {
		add("disbursements.require_funds_clearance", *g)
	}
	// CFG.3c-prep — Temporal dispatch toggle (home blob-only temporal_enabled): emit the explicit tri-state
	// value when set (nil = inherit default-true). Decompose echo-filters the default (true), keeping opt-outs.
	if t := s.TemporalEnabled; t != nil {
		add("workflows.temporal.enabled", *t)
	}
	// CFG.3c-prep — workflow stage-override map (home blob-only Settings.Workflows): emit when non-empty.
	if len(s.Workflows) > 0 {
		add("workflows.stage_overrides", s.Workflows)
	}
	// CFG.3c-prep — feature-flag map (home blob-only Settings.Features): emit when non-empty.
	if len(s.Features) > 0 {
		add("features.flags", s.Features)
	}
	// Composite #2 — move-inspection template override (CFG.3): emit when it's a real override.
	if !s.MoveInspectionTemplate.IsEmptyOverride() {
		add("inspections.move_in.templates", s.MoveInspectionTemplate)
	}
	// Composite #3 — charge-schedule barème override (CFG.3): emit when non-empty.
	if len(s.ChargeSchedule) > 0 {
		add("billing.charge_schedule", s.ChargeSchedule)
	}
	// Composite #4 — payment-method catalog override (CFG.3): emit when non-empty.
	if len(s.PaymentMethodCatalog) > 0 {
		add("payments.methods.available", s.PaymentMethodCatalog)
	}
	// CFG.5c+3c — tenant fee-catalog override (home blob-only lease_defaults.fee_catalog): emit when non-empty.
	if len(s.LeaseDefaults.FeeCatalog) > 0 {
		add("billing.fee_catalog", s.LeaseDefaults.FeeCatalog)
	}

	// Payment-profile family (mirror applyPaymentProfileKnob; non-zero/set-pointer wins).
	if pp := s.LeaseDefaults.PaymentProfile; pp != nil {
		if pp.Basis != "" {
			add("billing.payment_schedule.billing_basis", pp.Basis)
		}
		if pp.Frequency != "" {
			add("billing.payment_schedule.frequency", pp.Frequency)
		}
		if pp.DueDayOverflow != "" {
			add("billing.payment_schedule.day_overflow_policy", pp.DueDayOverflow)
		}
		if pp.DueDay != 0 {
			add("billing.payment_schedule.due_day", pp.DueDay)
		}
		if pp.GraceDays != nil {
			add("billing.payment_schedule.grace_period_days", *pp.GraceDays)
		}
		if pp.LeadTimeDays != nil {
			add("billing.payment_schedule.lead_time_days", *pp.LeadTimeDays)
		}
		if pp.FirstPayment.DepositMonths != 0 {
			add("billing.first_payment.security_deposit_months", pp.FirstPayment.DepositMonths)
		}
		if pp.FirstPayment.PrepaidRentMonths != nil {
			add("billing.first_payment.advance_rent_months", *pp.FirstPayment.PrepaidRentMonths)
		}
		if len(pp.FirstPayment.FeeCodes) > 0 {
			add("billing.first_payment.additional_charge_codes", pp.FirstPayment.FeeCodes)
		}
	}
	return out
}

// GetConfigLayerSnapshot returns the raw L2 (tenant) overrides for the
// resolver-managed knobs, so the effective-config read can label each knob's
// winning layer without the presentation layer reading the settings struct
// directly (config-resolver architecture contract). A nil field = no override.
func (r *SqlcTenantRepository) GetConfigLayerSnapshot(ctx context.Context, tenantID domain.ID) (tenantDomain.ConfigLayerSnapshot, error) {
	s, err := r.GetSettings(ctx, tenantID)
	if err != nil {
		return tenantDomain.ConfigLayerSnapshot{}, err
	}
	ov := map[string]any{}
	// A knob is "overridden" only when the tenant set a non-default value; an
	// absent key resolves to the inherited default in the effective read.
	// Keyed by the canonical namespaced config keys (CFG.1.5).
	if m := s.Accounting.OwnerStatementAttributionMode; m != "" {
		ov["statements.owner.attribution_basis"] = m
	}
	if sc := s.Generation.RenterGenerationSchedule; sc != nil && !sc.IsZero() {
		ov["statements.renter.generation_schedule"] = *sc
	}
	if sc := s.Generation.OwnerGenerationSchedule; sc != nil && !sc.IsZero() {
		ov["statements.owner.generation_schedule"] = *sc
	}
	if s.RenterPayment.AllowPartialPayments != nil {
		ov["payments.collection.allow_partial_payments"] = *s.RenterPayment.AllowPartialPayments
	}
	if s.RenterPayment.AllowOverpayment != nil {
		ov["payments.collection.allow_overpayments"] = *s.RenterPayment.AllowOverpayment
	}
	if s.Currency != "" {
		ov["localization.default_currency"] = s.Currency
	}
	if s.Timezone != "" {
		ov["localization.default_timezone"] = s.Timezone
	}
	if s.PrimaryLanguage != "" {
		ov["localization.primary_language"] = s.PrimaryLanguage
	}
	if len(s.SupportedLanguages) > 0 {
		ov["localization.supported_languages"] = s.SupportedLanguages
	}
	if s.AllowSelfRegistration {
		ov["identity.allow_self_registration"] = true
	}
	if s.DefaultUserRole != "" {
		ov["identity.default_user_role"] = s.DefaultUserRole
	}
	if s.MaxUsers != 0 {
		ov["limits.users.max_count"] = s.MaxUsers
	}
	if s.RegulatoryProfile != "" {
		ov["compliance.regulatory_profile"] = s.RegulatoryProfile
	}
	if cc := s.ControlCenterClose; cc.Enabled != nil || len(cc.TaskKeys) > 0 {
		ov["accounting.period_close.policy"] = cc
	}
	if g := s.DisbursementClearanceGateEnabled; g != nil {
		ov["disbursements.require_funds_clearance"] = *g
	}
	if t := s.TemporalEnabled; t != nil {
		ov["workflows.temporal.enabled"] = *t
	}
	if len(s.Workflows) > 0 {
		ov["workflows.stage_overrides"] = s.Workflows
	}
	if len(s.Features) > 0 {
		ov["features.flags"] = s.Features
	}
	if !s.MoveInspectionTemplate.IsEmptyOverride() {
		ov["inspections.move_in.templates"] = s.MoveInspectionTemplate
	}
	if len(s.ChargeSchedule) > 0 {
		ov["billing.charge_schedule"] = s.ChargeSchedule
	}
	if len(s.PaymentMethodCatalog) > 0 {
		ov["payments.methods.available"] = s.PaymentMethodCatalog
	}
	if len(s.LeaseDefaults.FeeCatalog) > 0 {
		ov["billing.fee_catalog"] = s.LeaseDefaults.FeeCatalog
	}
	// billing.renewal.* and the other generic registry knobs are not mirrored on
	// TenantSettings, so pass them through
	// from the raw L2 overrides (typed) — otherwise a tenant's saved renewal config never resolves.
	if r.l2Reader != nil {
		if raw, oerr := r.l2Reader.GetTenantOverrides(ctx, tenantID); oerr == nil {
			if rm, ok := raw.Get("billing.renewal.recollect_deposit"); ok {
				var b bool
				if json.Unmarshal(rm, &b) == nil {
					ov["billing.renewal.recollect_deposit"] = b
				}
			}
			if rm, ok := raw.Get("billing.renewal.advance_rent_months"); ok {
				var n int
				if json.Unmarshal(rm, &n) == nil {
					ov["billing.renewal.advance_rent_months"] = n
				}
			}
			if rm, ok := raw.Get("billing.renewal.fee_codes"); ok {
				var ss []string
				if json.Unmarshal(rm, &ss) == nil {
					ov["billing.renewal.fee_codes"] = ss
				}
			}
			// Every other agency-level registry knob the agency saved (e.g.
			// approvals.lease_terms.mode, leasing.proforma_validity_days,
			// leasing.deposit_custody_default) — without this a saved override is
			// stored but never resolves. Typed passthroughs above win.
			for _, d := range customizations.Registry() {
				if _, done := ov[d.Key]; done || d.Secret || !d.AllowsLayer(customizations.LayerTenant) {
					continue
				}
				if rm, ok := raw.Get(d.Key); ok {
					var v any
					if json.Unmarshal(rm, &v) == nil && v != nil {
						ov[d.Key] = v
					}
				}
			}
		}
	}
	return tenantDomain.ConfigLayerSnapshot{Overrides: ov}, nil
}

// applyKnobToSettings maps one knob key to its settings field and assigns the
// decoded value. All settings-field access is confined to this repository file.
func applyKnobToSettings(s *tenantDomain.TenantSettings, key string, raw json.RawMessage) {
	// Normalize a legacy key to its canonical namespaced name (CFG.1.5), so both an
	// un-upgraded FE (old keys) and new callers resolve to the same case below. The
	// struct FIELDS (and therefore the stored organizations.settings JSONB) are
	// unchanged — only the config-key identifiers were renamed.
	key = customizations.CanonicalKey(key)
	switch key {
	case "statements.owner.attribution_basis":
		var v string
		if json.Unmarshal(raw, &v) == nil {
			s.Accounting.OwnerStatementAttributionMode = v
		}
	case "statements.renter.generation_schedule":
		if sched := decodeGenerationSchedule(raw); sched != nil {
			s.Generation.RenterGenerationSchedule = sched
		}
	case "statements.owner.generation_schedule":
		if sched := decodeGenerationSchedule(raw); sched != nil {
			s.Generation.OwnerGenerationSchedule = sched
		}
	case "payments.collection.allow_partial_payments":
		assignBoolPtr(raw, &s.RenterPayment.AllowPartialPayments)
	case "payments.collection.allow_overpayments":
		assignBoolPtr(raw, &s.RenterPayment.AllowOverpayment)
	case "localization.default_currency":
		assignString(raw, &s.Currency)
	case "localization.default_timezone":
		assignString(raw, &s.Timezone)
	case "localization.primary_language":
		assignString(raw, &s.PrimaryLanguage)
	case "localization.supported_languages":
		var langs []string
		if json.Unmarshal(raw, &langs) == nil {
			s.SupportedLanguages = langs
		}
	case "identity.allow_self_registration":
		assignBool(raw, &s.AllowSelfRegistration)
	case "identity.default_user_role":
		assignString(raw, &s.DefaultUserRole)
	case "limits.users.max_count":
		assignInt(raw, &s.MaxUsers)
	case "compliance.regulatory_profile":
		assignString(raw, &s.RegulatoryProfile)
	case "accounting.period_close.policy":
		// Composite #6 — the whole {enabled, task_keys} object (CFG.3).
		var cfg tenantDomain.ControlCenterCloseConfig
		if json.Unmarshal(raw, &cfg) == nil {
			s.ControlCenterClose = cfg
		}
	case "disbursements.require_funds_clearance":
		// #5 — the per-tenant tri-state gate override (CFG.3). The store only ever holds
		// an explicit true/false (no echo suppression), so a null never reaches here.
		assignBoolPtr(raw, &s.DisbursementClearanceGateEnabled)
	case "workflows.temporal.enabled":
		// CFG.3c-prep — the per-tenant Temporal dispatch toggle (tri-state *bool). Echo-suppressed, so the
		// store holds only an explicit opt-out (false); the overlay assigns it over the blob value.
		assignBoolPtr(raw, &s.TemporalEnabled)
	case "workflows.stage_overrides":
		// CFG.3c-prep — the per-tenant workflow stage-override map (home blob-only Settings.Workflows).
		var wf map[string]domain.TenantWorkflowOverrides
		if json.Unmarshal(raw, &wf) == nil {
			s.Workflows = wf
		}
	case "features.flags":
		// CFG.3c-prep — the per-tenant feature-flag map (home blob-only Settings.Features).
		var ff map[string]bool
		if json.Unmarshal(raw, &ff) == nil {
			s.Features = ff
		}
	case "inspections.move_in.templates":
		// Composite #2 — the whole variant-agnostic move-inspection template override (CFG.3).
		var tpl customizations.MoveInspectionTemplate
		if json.Unmarshal(raw, &tpl) == nil {
			s.MoveInspectionTemplate = tpl
		}
	case "billing.charge_schedule":
		// Composite #3 — the restoration charge barème override (CFG.3).
		var sched customizations.ChargeSchedule
		if json.Unmarshal(raw, &sched) == nil {
			s.ChargeSchedule = sched
		}
	case "payments.methods.available":
		// Composite #4 — the tenant payment-method catalog override (CFG.3).
		var cat []customizations.PaymentMethodDef
		if json.Unmarshal(raw, &cat) == nil {
			s.PaymentMethodCatalog = cat
		}
	case "billing.fee_catalog":
		// CFG.5c+3c — the tenant fee-catalog override (home blob-only lease_defaults.fee_catalog).
		var fees []tenantDomain.CatalogFee
		if json.Unmarshal(raw, &fees) == nil {
			s.LeaseDefaults.FeeCatalog = fees
		}
	default:
		if strings.HasPrefix(key, "billing.payment_schedule.") || strings.HasPrefix(key, "billing.first_payment.") {
			applyPaymentProfileKnob(s, key, raw)
		}
	}
}

func decodeGenerationSchedule(raw json.RawMessage) *scheduling.GenerationSchedule {
	var sched scheduling.GenerationSchedule
	if json.Unmarshal(raw, &sched) != nil {
		return nil
	}
	return &sched
}

// applyPaymentProfileKnob sets one leaf of the tenant's payment_profile VO,
// leaving the other fields intact (the mutator runs against the current settings).
func applyPaymentProfileKnob(s *tenantDomain.TenantSettings, key string, raw json.RawMessage) {
	if s.LeaseDefaults.PaymentProfile == nil {
		s.LeaseDefaults.PaymentProfile = &tenantDomain.PaymentProfileSnapshot{}
	}
	pp := s.LeaseDefaults.PaymentProfile
	// key is already canonical (normalized by applyKnobToSettings).
	switch key {
	case "billing.payment_schedule.billing_basis":
		assignString(raw, &pp.Basis)
	case "billing.payment_schedule.frequency":
		assignString(raw, &pp.Frequency)
	case "billing.payment_schedule.day_overflow_policy":
		assignString(raw, &pp.DueDayOverflow)
	case "billing.payment_schedule.due_day":
		assignInt(raw, &pp.DueDay)
	case "billing.payment_schedule.grace_period_days":
		assignIntPtr(raw, &pp.GraceDays)
	case "billing.payment_schedule.lead_time_days":
		assignIntPtr(raw, &pp.LeadTimeDays)
	case "billing.first_payment.security_deposit_months":
		assignInt(raw, &pp.FirstPayment.DepositMonths)
	case "billing.first_payment.advance_rent_months":
		assignIntPtr(raw, &pp.FirstPayment.PrepaidRentMonths)
	case "billing.first_payment.additional_charge_codes":
		var codes []string
		if json.Unmarshal(raw, &codes) == nil {
			pp.FirstPayment.FeeCodes = codes
		}
	}
}

func assignString(raw json.RawMessage, dst *string) {
	var v string
	if json.Unmarshal(raw, &v) == nil {
		*dst = v
	}
}

func assignInt(raw json.RawMessage, dst *int) {
	var n int
	if json.Unmarshal(raw, &n) == nil {
		*dst = n
	}
}

func assignBool(raw json.RawMessage, dst *bool) {
	var b bool
	if json.Unmarshal(raw, &b) == nil {
		*dst = b
	}
}

func assignBoolPtr(raw json.RawMessage, dst **bool) {
	var b bool
	if json.Unmarshal(raw, &b) == nil {
		*dst = &b
	}
}

func assignIntPtr(raw json.RawMessage, dst **int) {
	var n int
	if json.Unmarshal(raw, &n) == nil {
		*dst = &n
	}
}
