// Package handlers — config_layer_handlers.go
//
// Per-LAYER config reads (platform-admin tier): inspect a single layer of the
// L0→L2 ladder in isolation, rather than the merged /config/effective view. This
// is what lets an operator diff layers and confirm the ladder behaves —
//
//	GET /api/v1/admin/config/platform            L0 — defaults of record (every registry knob + the L0 fee catalog)
//	GET /api/v1/admin/config/countries           L1 — the country packs (regulatory profiles), summarized
//	GET /api/v1/admin/config/countries/:code     L1 — one country pack's contribution, config-shaped
//
// All SystemAdminOnly (see config_routes.go). The responses reuse the effective
// read's knob/composite shapes so a layer reads the same as /config/effective,
// only scoped to one layer with every item tagged at that layer.
package handlers

import (
	"encoding/json"
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/presentation"
)

// configLayerResponse is one layer resolved in isolation (platform or a country
// pack): the knobs it defines + the composites it carries, every item tagged at
// this layer. Mirrors configEffectiveResponse so a layer diffs cleanly against the
// merged effective view.
type configLayerResponse struct {
	Layer      string               `json:"layer"` // platform | country
	Country    string               `json:"country,omitempty"`
	ProfileID  string               `json:"profile_id,omitempty"`
	Region     string               `json:"region,omitempty"`
	Count      int                  `json:"count"`
	Knobs      []effectiveKnob      `json:"knobs"`
	Composites []effectiveComposite `json:"composites,omitempty"`
	// Tax is the country's L1 tax sub-tree (config.country_profiles.config.tax), surfaced for inspection
	// on the country read (CFG.2b). Omitted when no tax reader is wired or the country has no tax config;
	// a `_needs_review` object flags a country whose fiscal values are still placeholder.
	Tax json.RawMessage `json:"tax,omitempty"`

	// Go-baseline version header (platform layer only). BaselineVersion is the recorded version of the Go
	// defaults-of-record; BaselineFingerprint is the running build's registry fingerprint;
	// BaselineMatchesRecorded is false when they diverge (the running baseline differs from what's recorded
	// — a drift signal).
	BaselineVersion         *int   `json:"baseline_version,omitempty"`
	BaselineFingerprint     string `json:"baseline_fingerprint,omitempty"`
	BaselineMatchesRecorded *bool  `json:"baseline_matches_recorded,omitempty"`
}

// countrySummary is one country pack in the list view.
type countrySummary struct {
	ProfileID string   `json:"profile_id"`
	Name      string   `json:"name"`
	Region    string   `json:"region"`
	Countries []string `json:"countries"`
	IsActive  bool     `json:"is_active"`
	Sets      []string `json:"sets"` // which config sections the pack's defaults define
}

type countriesResponse struct {
	Count     int              `json:"count"`
	Countries []countrySummary `json:"countries"`
}

// l1Defaults is the subset of a pack's config.defaults the per-layer read surfaces.
// Mirrors the resolver's packDefaults (kept local so this handler doesn't import
// the resolvers package); fields it doesn't surface are simply ignored by json.
type l1Defaults struct {
	FeeCatalog              []tenantDomain.CatalogFee            `json:"fee_catalog,omitempty"`
	PaymentProfile          *tenantDomain.PaymentProfileSnapshot `json:"payment_profile,omitempty"`
	Currency                string                               `json:"currency,omitempty"`
	InvoiceTaxLine          string                               `json:"invoice_tax_line,omitempty"`
	DepositCustody          string                               `json:"deposit_custody,omitempty"`
	PartyTitles             *bool                                `json:"party_titles,omitempty"`
	DefaultDialCode         string                               `json:"default_dial_code,omitempty"`
	PreferredPhoneCountries []string                             `json:"preferred_phone_countries,omitempty"`
	PaymentMethods          json.RawMessage                      `json:"payment_methods,omitempty"`
	RenterDocumentCulture   json.RawMessage                      `json:"renter_document_culture,omitempty"`
	ChargeSchedule          json.RawMessage                      `json:"charge_schedule,omitempty"`
	MoveInspectionTemplate  json.RawMessage                      `json:"move_inspection_template,omitempty"`
}

// GetConfigPlatform returns the L0 platform layer: every registry knob at its
// default-of-record + the L0 fee catalog, all tagged level=platform. Tenant-
// independent — the same for every tenant. (platform_configs overrides are
// overrides-only and empty by design, so the registry defaults are the L0 truth.)
//
// Route: GET /api/v1/admin/config/platform
func (h *CustomizationsHandler) GetConfigPlatform(c *gin.Context) {
	defs := customizations.Registry()

	// Overlay live L0 overrides (CFG.6) on top of the registry defaults so the admin view shows the
	// EFFECTIVE L0, not just the code floor. Nil-safe: no writer / read error → registry defaults only.
	var overrides map[string]json.RawMessage
	if h.platformWriter != nil {
		if ov, err := h.platformWriter.ListOverrides(c.Request.Context()); err == nil {
			overrides = ov
		}
	}

	knobs := make([]effectiveKnob, 0, len(defs))
	for _, d := range defs {
		k := effectiveKnob{
			Key: d.Key, Type: string(d.Type), Group: string(d.Group),
			Value: d.Default, Level: levelPlatform, Origin: originInherited,
			Impact: d.Impact, Secret: d.Secret,
		}
		if raw, ok := overrides[d.Key]; ok {
			k.Origin = originOverride // an explicit admin override row exists for this key
			var v any
			if json.Unmarshal(raw, &v) == nil {
				k.Value = v
			}
		}
		if d.Secret {
			k.Value = nil
		}
		knobs = append(knobs, k)
	}

	selected := map[string]bool{}
	for _, code := range platformFeeCodes(defs) {
		selected[code] = true
	}
	platformLevel := func(string) string { return levelPlatform }
	// Renewal fee selection at L0 (registry default — empty today).
	renewalSel := map[string]bool{}
	if d, ok := customizations.Def("billing.renewal.fee_codes"); ok {
		for _, code := range coerceStringList(d.Default) {
			renewalSel[code] = true
		}
	}
	composites := []effectiveComposite{buildFeeComposite(h.platform, platformLevel, selected, renewalSel)}

	resp := configLayerResponse{
		Layer: levelPlatform, Count: len(knobs), Knobs: knobs, Composites: composites,
		BaselineFingerprint: customizations.BaselineFingerprint(),
	}
	// Go-baseline version header: the recorded version + whether the running build's fingerprint matches it.
	if h.platformWriter != nil {
		if bv, found, err := h.platformWriter.LatestBaseline(c.Request.Context()); err == nil && found {
			v := bv.Version
			resp.BaselineVersion = &v
			matches := bv.Fingerprint == resp.BaselineFingerprint
			resp.BaselineMatchesRecorded = &matches
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Platform configuration (L0)", resp)
}

// GetConfigPlatformBaselines lists the recorded Go-baseline versions (newest first) — the history of how
// the registry's defaults-of-record changed across deploys, with each snapshot for diff / rollback.
//
// Route: GET /api/v1/admin/config/platform/baselines
func (h *CustomizationsHandler) GetConfigPlatformBaselines(c *gin.Context) {
	if h.platformWriter == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Platform baseline history is not available", nil)
		return
	}
	versions, err := h.platformWriter.ListBaselines(c.Request.Context())
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list baseline versions", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Go-baseline versions", gin.H{
		"current_fingerprint": customizations.BaselineFingerprint(),
		"count":               len(versions),
		"versions":            versions,
	})
}

// PatchConfigPlatform sets or clears a platform-admin L0 override (CFG.6).
//
//	{"key":"localization.default_currency","value":"XOF","reason":"..."}  → set
//	{"key":"localization.default_currency"}  (value absent or null)        → clear (revert to the Go floor)
//
// The /admin/config group is already SystemAdminOnly, so reaching here means a platform admin. The empty
// table is the Go floor, so a cleared key simply re-inherits it. Scalar knobs are validated against the
// registry; struct-prefix knobs (e.g. billing.payment_schedule) against a domain-registered validator.
//
// Route: PATCH /api/v1/admin/config/platform
func (h *CustomizationsHandler) PatchConfigPlatform(c *gin.Context) {
	if h.platformWriter == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Platform config write is not available", nil)
		return
	}

	var req struct {
		Key    string          `json:"key"`
		Value  json.RawMessage `json:"value,omitempty"`
		Reason string          `json:"reason,omitempty"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_BODY", "Invalid request payload", err)
		return
	}
	if req.Key == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_BODY", "key is required", nil)
		return
	}

	actor := actingUserID(c)
	ctx := c.Request.Context()

	// value absent or explicit JSON null → clear the override (revert to the Go floor).
	if len(req.Value) == 0 || string(req.Value) == "null" {
		existed, err := h.platformWriter.DeleteOverride(ctx, req.Key, actor, changeReason(c, req.Reason))
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to clear platform override", err)
			return
		}
		msg := "Platform override cleared (reverted to default)"
		if !existed {
			msg = "No platform override to clear for that key"
		}
		presentation.SendSuccessResponse(c, http.StatusOK, msg, gin.H{"key": req.Key, "cleared": existed})
		return
	}

	// set: validate the value (struct-prefix validator if registered, else registry scalar validation —
	// which also rejects an unknown key).
	if err := h.platformValidators.Validate(req.Key, req.Value); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_INVALID_VALUE", err.Error(), nil)
		return
	}
	if err := h.platformWriter.SetOverride(ctx, req.Key, req.Value, actor, changeReason(c, req.Reason)); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to set platform override", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Platform override set", gin.H{"key": req.Key})
}

// GetConfigCountries lists the L1 country packs (regulatory profiles) with a
// summary of which config sections each defines.
//
// Route: GET /api/v1/admin/config/countries
func (h *CustomizationsHandler) GetConfigCountries(c *gin.Context) {
	if h.profiles == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Country-pack reads are not available", nil)
		return
	}
	packs, err := h.profiles.List(c.Request.Context())
	if err != nil {
		sendEffectiveReadError(c, err)
		return
	}
	out := make([]countrySummary, 0, len(packs))
	for i := range packs {
		p := packs[i]
		out = append(out, countrySummary{
			ProfileID: p.ID, Name: p.Name, Region: p.Region,
			Countries: p.Countries, IsActive: p.IsActive,
			Sets: packSections(p.Config.Defaults),
		})
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Country packs (L1)", countriesResponse{
		Count: len(out), Countries: out,
	})
}

// GetConfigCountry returns one country pack's L1 contribution, config-shaped: the
// knobs it defines (payment schedule / first payment / currency / tax line / dial
// code) + its fee catalog composite, all tagged level=country. Only the keys the
// pack actually sets appear — a layer view shows contributions, not a full merge.
//
// Route: GET /api/v1/admin/config/countries/:code
func (h *CustomizationsHandler) GetConfigCountry(c *gin.Context) {
	if h.profiles == nil {
		presentation.SendErrorResponse(c, http.StatusNotImplemented, "Country-pack reads are not available", nil)
		return
	}
	code := c.Param("code")
	if code == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "CONFIG_COUNTRY_REQUIRED", "country code is required", nil)
		return
	}

	pack, err := h.profiles.GetMostSpecificByCountry(c.Request.Context(), code)
	if err != nil {
		sendEffectiveReadError(c, err)
		return
	}
	if pack == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "CONFIG_COUNTRY_NOT_FOUND", "no country pack covers "+code, nil)
		return
	}

	var defaults l1Defaults
	if len(pack.Config.Defaults) > 0 {
		if err := json.Unmarshal(pack.Config.Defaults, &defaults); err != nil {
			sendEffectiveReadError(c, err)
			return
		}
	}

	knobs := l1Knobs(defaults)
	var composites []effectiveComposite
	if len(defaults.FeeCatalog) > 0 {
		selected := map[string]bool{}
		if defaults.PaymentProfile != nil {
			for _, fc := range defaults.PaymentProfile.FirstPayment.FeeCodes {
				selected[fc] = true
			}
		}
		countryLevel := func(string) string { return levelCountry }
		// Packs don't carry a renewal fee selection yet (billing.renewal.* is L0→L2 today).
		composites = append(composites, buildFeeComposite(defaults.FeeCatalog, countryLevel, selected, nil))
	}

	// Surface the L1 tax sub-tree for inspection (CFG.2b) when a tax reader is wired. Best-effort: a read
	// error degrades to omitting `tax` rather than failing the whole country read.
	var taxRaw json.RawMessage
	if h.countryTax != nil {
		if raw, ok, taxErr := h.countryTax.ResolveCountryTaxRaw(c.Request.Context(), code); taxErr == nil && ok {
			taxRaw = raw
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Country pack (L1)", configLayerResponse{
		Layer: levelCountry, Country: code, ProfileID: pack.ID, Region: pack.Region,
		Count: len(knobs), Knobs: knobs, Composites: composites, Tax: taxRaw,
	})
}

// ─── L1 → knob mapping ──────────────────────────────────────────────────────────

// l1Knobs maps a pack's config.defaults to the registry knobs it defines, tagged
// level=country. Only non-zero fields are emitted (a pack contributes a subset).
func l1Knobs(d l1Defaults) []effectiveKnob {
	var ks []effectiveKnob
	add := func(key, typ string, val any) {
		ks = append(ks, effectiveKnob{Key: key, Type: typ, Group: string(customizations.GroupFinancial), Value: val, Level: levelCountry, Origin: originInherited})
	}
	if d.Currency != "" {
		add("localization.default_currency", "string", d.Currency)
	}
	if d.InvoiceTaxLine != "" {
		add("billing.invoice.tax_line_mode", "enum", d.InvoiceTaxLine)
	}
	if d.DefaultDialCode != "" {
		add("localization.default_dial_code", "string", d.DefaultDialCode)
	}
	if len(d.PreferredPhoneCountries) > 0 {
		add("localization.preferred_phone_countries", "json", d.PreferredPhoneCountries)
	}
	if d.DepositCustody != "" {
		add("leasing.deposit_custody_default", "enum", d.DepositCustody)
	}
	if d.PartyTitles != nil {
		add("localization.party_titles", "bool", *d.PartyTitles)
	}
	if p := d.PaymentProfile; p != nil {
		if p.Basis != "" {
			add("billing.payment_schedule.billing_basis", "enum", p.Basis)
		}
		if p.Frequency != "" {
			add("billing.payment_schedule.frequency", "enum", p.Frequency)
		}
		if p.DueDay != 0 {
			add("billing.payment_schedule.due_day", "int", p.DueDay)
		}
		if p.DueDayOverflow != "" {
			add("billing.payment_schedule.day_overflow_policy", "enum", p.DueDayOverflow)
		}
		if p.GraceDays != nil {
			add("billing.payment_schedule.grace_period_days", "int", *p.GraceDays)
		}
		if p.LeadTimeDays != nil {
			add("billing.payment_schedule.lead_time_days", "int", *p.LeadTimeDays)
		}
		if p.FirstPayment.DepositMonths != 0 {
			add("billing.first_payment.security_deposit_months", "int", p.FirstPayment.DepositMonths)
		}
		if p.FirstPayment.PrepaidRentMonths != nil {
			add("billing.first_payment.advance_rent_months", "int", *p.FirstPayment.PrepaidRentMonths)
		}
		if len(p.FirstPayment.FeeCodes) > 0 {
			add("billing.first_payment.additional_charge_codes", "json", append([]string(nil), p.FirstPayment.FeeCodes...))
		}
	}
	return ks
}

// platformFeeCodes returns the L0 default first-payment fee selection from the
// registry (billing.first_payment.additional_charge_codes default).
func platformFeeCodes(defs []customizations.ConfigDef) []string {
	for _, d := range defs {
		if d.Key == "billing.first_payment.additional_charge_codes" {
			switch v := d.Default.(type) {
			case []string:
				return v
			case []any:
				out := make([]string, 0, len(v))
				for _, e := range v {
					if s, ok := e.(string); ok {
						out = append(out, s)
					}
				}
				return out
			}
		}
	}
	return nil
}

// packSections lists the config.defaults sections a pack populates (for the list
// summary), in a stable order.
func packSections(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil {
		return nil
	}
	out := make([]string, 0, len(m))
	for k, v := range m {
		if len(v) == 0 || string(v) == "null" {
			continue
		}
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
