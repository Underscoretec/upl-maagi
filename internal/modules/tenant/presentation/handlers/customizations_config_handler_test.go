package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

// GetConfigSchema touches no handler fields (the registry is static), so the
// zero-value struct is a valid receiver for this read.
func newSchemaTestHandler() *CustomizationsHandler { return &CustomizationsHandler{} }

func doGetConfigSchema(t *testing.T) map[string]any {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/customizations/config/schema", nil)

	newSchemaTestHandler().GetConfigSchema(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	var env map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal response: %v; body=%s", err, w.Body.String())
	}
	return env
}

func TestGetConfigSchema_ReturnsEveryRegistryKnob(t *testing.T) {
	env := doGetConfigSchema(t)

	data, ok := env["data"].(map[string]any)
	if !ok {
		t.Fatalf("response missing data object: %v", env)
	}
	knobs, ok := data["knobs"].([]any)
	if !ok {
		t.Fatalf("data.knobs is not an array: %v", data)
	}

	want := len(customizations.Registry())
	if len(knobs) != want {
		t.Fatalf("returned %d knobs, want %d (full registry)", len(knobs), want)
	}

	// Every registry key must be present exactly once.
	seen := make(map[string]bool, len(knobs))
	for _, raw := range knobs {
		k, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("knob is not an object: %v", raw)
		}
		key, _ := k["key"].(string)
		if key == "" {
			t.Fatalf("knob has empty key: %v", k)
		}
		if seen[key] {
			t.Fatalf("duplicate knob key: %s", key)
		}
		seen[key] = true

		// min_role is always populated (defaulted to agency_admin).
		if role, _ := k["min_role"].(string); role == "" {
			t.Fatalf("knob %s has empty min_role", key)
		}
		// type is always populated.
		if typ, _ := k["type"].(string); typ == "" {
			t.Fatalf("knob %s has empty type", key)
		}
	}

	for _, d := range customizations.Registry() {
		if !seen[d.Key] {
			t.Errorf("registry key %q missing from schema response", d.Key)
		}
	}
}

func TestGetConfigSchema_DefaultsMinRoleToAgencyAdmin(t *testing.T) {
	env := doGetConfigSchema(t)
	data := env["data"].(map[string]any)
	knobs := data["knobs"].([]any)

	byKey := make(map[string]map[string]any, len(knobs))
	for _, raw := range knobs {
		k := raw.(map[string]any)
		byKey[k["key"].(string)] = k
	}

	for _, d := range customizations.Registry() {
		got := byKey[d.Key]["min_role"].(string)
		want := string(d.EffectiveMinRole())
		if got != want {
			t.Errorf("knob %s min_role = %q, want %q", d.Key, got, want)
		}
	}
}

// ─── Effective-config read ──────────────────────────────────────────────────────

type fakeTenantReader struct {
	ld       tenantDomain.LeaseDefaults
	settings tenantDomain.TenantSettings
	country  string
}

func (f fakeTenantReader) GetLeaseDefaults(context.Context, domain.ID) (tenantDomain.LeaseDefaults, error) {
	return f.ld, nil
}
func (f fakeTenantReader) GetConfigLayerSnapshot(context.Context, domain.ID) (tenantDomain.ConfigLayerSnapshot, error) {
	// Derive the override map from the fixture settings (mirrors the repo).
	ov := map[string]any{}
	if m := f.settings.Accounting.OwnerStatementAttributionMode; m != "" {
		ov["statements.owner.attribution_basis"] = m
	}
	if sc := f.settings.Generation.RenterGenerationSchedule; sc != nil && !sc.IsZero() {
		ov["statements.renter.generation_schedule"] = *sc
	}
	if sc := f.settings.Generation.OwnerGenerationSchedule; sc != nil && !sc.IsZero() {
		ov["statements.owner.generation_schedule"] = *sc
	}
	if f.settings.Currency != "" {
		ov["localization.default_currency"] = f.settings.Currency
	}
	return tenantDomain.ConfigLayerSnapshot{Overrides: ov}, nil
}
func (f fakeTenantReader) GetCountry(context.Context, domain.ID) (string, error) {
	return f.country, nil
}

type fakePackReader struct {
	profile *tenantDomain.PaymentProfileSnapshot
}

func (f fakePackReader) GetFeeCatalogForTenant(context.Context, domain.ID) ([]tenantDomain.CatalogFee, error) {
	return nil, nil
}
func (f fakePackReader) GetPaymentProfileForTenant(context.Context, domain.ID) (*tenantDomain.PaymentProfileSnapshot, error) {
	return f.profile, nil
}

// fakeFeeCatalogResolver returns a fixed merged catalog + per-code provenance so
// the composite emission can be asserted without a DB.
type fakeFeeCatalogResolver struct {
	catalog    []tenantDomain.CatalogFee
	provenance map[string]customizations.Layer
}

func (f fakeFeeCatalogResolver) Resolve(context.Context, domain.ID) ([]tenantDomain.CatalogFee, error) {
	return f.catalog, nil
}
func (f fakeFeeCatalogResolver) ResolveWithProvenance(context.Context, domain.ID) ([]tenantDomain.CatalogFee, map[string]customizations.Layer, error) {
	return f.catalog, f.provenance, nil
}

// The fee catalog surfaces in GET /config/effective as a composite: each fee's
// RULE (kind/amount/applies_when) + the layer that defined it + whether it's
// selected for the first invoice — rent-free.
func TestGetConfigEffective_FeeCatalogComposite(t *testing.T) {
	h := &CustomizationsHandler{
		tenant: fakeTenantReader{
			// Tenant selects agency_fee for the first payment (L2).
			ld: tenantDomain.LeaseDefaults{
				PaymentProfile: &tenantDomain.PaymentProfileSnapshot{
					FirstPayment: tenantDomain.FirstPaymentConfigSnapshot{FeeCodes: []string{"agency_fee"}},
				},
			},
		},
		pack: fakePackReader{},
		resolver: fakeFeeCatalogResolver{
			catalog: []tenantDomain.CatalogFee{
				{Code: "agency_fee", DefaultKind: "percent_of_monthly_rent", DefaultAmount: "100", Currency: "XOF", Translations: map[string]string{"fr": "honoraires agence"}},
				{Code: "registration_fee", DefaultKind: "percent_of_base", DefaultAmount: "250", Base: "monthly_rent", Translations: map[string]string{"en": "Registration"}},
			},
			provenance: map[string]customizations.Layer{
				"agency_fee":       customizations.LayerTenant,
				"registration_fee": customizations.LayerCountry,
			},
		},
	}

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/customizations/config/effective", nil)
	c.Set("tenant_id", domain.NewID())
	h.GetConfigEffective(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}

	var env map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	data := env["data"].(map[string]any)
	comps, ok := data["composites"].([]any)
	if !ok || len(comps) != 1 {
		t.Fatalf("composites = %v, want 1 (fee_catalog)", data["composites"])
	}
	comp := comps[0].(map[string]any)
	if comp["key"] != "billing.fee_catalog" || comp["type"] != "composite" {
		t.Fatalf("composite meta = %+v", comp)
	}

	byCode := map[string]map[string]any{}
	for _, raw := range comp["entries"].([]any) {
		e := raw.(map[string]any)
		byCode[e["code"].(string)] = e
	}
	if af := byCode["agency_fee"]; af["level"] != "tenant" || af["origin"] != "custom" || af["in_first_payment"] != true || af["kind"] != "percent_of_monthly_rent" {
		t.Errorf("agency_fee = %+v, want level=tenant origin=custom in_first_payment=true kind=percent_of_monthly_rent", af)
	}
	if rf := byCode["registration_fee"]; rf["level"] != "country" || rf["origin"] != "inherited" || rf["in_first_payment"] != false {
		t.Errorf("registration_fee = %+v, want level=country origin=inherited in_first_payment=false", rf)
	}
}

// fakeEntityConfig is an EntityConfigReader stub returning a fixed L3 override map.
type fakeEntityConfig struct{ ov customizations.EntityOverrides }

func (f fakeEntityConfig) GetEntityOverrides(context.Context, customizations.EntityRef) (customizations.EntityOverrides, error) {
	return f.ov, nil
}

// GET /config/effective?entity_type=lease&entity_id= resolves through L3: the entity override wins and
// is tagged "entity"/"custom"; non-overridden knobs keep their lower-layer level.
func TestGetConfigEffective_EntityScope(t *testing.T) {
	ownership := customizations.NewEntityOwnership()
	ownership.Register(customizations.EntityKindLease, func(context.Context, domain.ID, domain.ID) (bool, error) { return true, nil })
	h := &CustomizationsHandler{
		tenant: fakeTenantReader{}, pack: fakePackReader{},
		entityConfig: fakeEntityConfig{ov: customizations.EntityOverrides{Overrides: map[string]json.RawMessage{
			"billing.payment_schedule.due_day": json.RawMessage(`9`),
		}}},
		ownership: ownership,
	}

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	leaseID := domain.NewID()
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/config/effective?entity_type=lease&entity_id="+leaseID.String(), nil)
	c.Set("tenant_id", domain.NewID())
	h.GetConfigEffective(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var env map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &env)
	data := env["data"].(map[string]any)
	if data["entity_type"] != "lease" {
		t.Errorf("entity_type = %v", data["entity_type"])
	}
	byKey := map[string]map[string]any{}
	for _, raw := range data["knobs"].([]any) {
		k := raw.(map[string]any)
		byKey[k["key"].(string)] = k
	}
	if dd := byKey["billing.payment_schedule.due_day"]; dd["value"] != float64(9) || dd["level"] != "entity" || dd["origin"] != "custom" {
		t.Errorf("due_day = %+v, want value=9 level=entity origin=custom", dd)
	}
	// A knob the entity didn't override keeps its platform default.
	if b := byKey["billing.payment_schedule.billing_basis"]; b["level"] != "platform" {
		t.Errorf("billing_basis level = %v, want platform (not entity)", b["level"])
	}
}

// A foreign/absent entity → 404 (ownership check fails).
func TestGetConfigEffective_EntityNotFound(t *testing.T) {
	ownership := customizations.NewEntityOwnership()
	ownership.Register(customizations.EntityKindLease, func(context.Context, domain.ID, domain.ID) (bool, error) { return false, nil })
	h := &CustomizationsHandler{
		tenant: fakeTenantReader{}, pack: fakePackReader{},
		entityConfig: fakeEntityConfig{}, ownership: ownership,
	}
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/config/effective?entity_type=lease&entity_id="+domain.NewID().String(), nil)
	c.Set("tenant_id", domain.NewID())
	h.GetConfigEffective(c)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status=%d, want 404", w.Code)
	}
}

// fakeEntityWriter captures ApplyEntityOverrides calls.
type fakeEntityWriter struct {
	calls  int
	writes []customizations.ConfigKnobWrite
	ref    customizations.EntityRef
}

func (f *fakeEntityWriter) ApplyEntityOverrides(_ context.Context, ref customizations.EntityRef, _ *domain.ID, _ string, writes []customizations.ConfigKnobWrite) error {
	f.calls++
	f.ref = ref
	f.writes = writes
	return nil
}

func doPatchEntityConfig(t *testing.T, h *CustomizationsHandler, query, body string) (int, map[string]any) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPatch, "/api/v1/config"+query, strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("tenant_id", domain.NewID())
	h.PatchEntityConfig(c)
	var env map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &env)
	return w.Code, env
}

func newEntityWriteHandler(writer *fakeEntityWriter, exists bool) *CustomizationsHandler {
	own := customizations.NewEntityOwnership()
	own.Register(customizations.EntityKindLease, func(context.Context, domain.ID, domain.ID) (bool, error) { return exists, nil })
	return &CustomizationsHandler{entityWriter: writer, ownership: own}
}

// A valid lease-overridable key writes through to the store.
func TestPatchEntityConfig_Success(t *testing.T) {
	writer := &fakeEntityWriter{}
	h := newEntityWriteHandler(writer, true)
	q := "?entity_type=lease&entity_id=" + domain.NewID().String()
	code, _ := doPatchEntityConfig(t, h, q, `{"key":"billing.payment_schedule.due_day","value":7}`)
	if code != http.StatusOK {
		t.Fatalf("status=%d, want 200", code)
	}
	if writer.calls != 1 || len(writer.writes) != 1 || writer.writes[0].Key != "billing.payment_schedule.due_day" {
		t.Errorf("writer got calls=%d writes=%+v", writer.calls, writer.writes)
	}
	if writer.ref.Type != "lease" {
		t.Errorf("ref.Type = %s", writer.ref.Type)
	}
}

// A key not overridable at the entity layer → 403, no write.
func TestPatchEntityConfig_ScopeRejected(t *testing.T) {
	writer := &fakeEntityWriter{}
	h := newEntityWriteHandler(writer, true)
	q := "?entity_type=lease&entity_id=" + domain.NewID().String()
	// limits.users.max_count is L0-only ({}), not entity-overridable.
	code, _ := doPatchEntityConfig(t, h, q, `{"key":"limits.users.max_count","value":5}`)
	if code != http.StatusForbidden {
		t.Fatalf("status=%d, want 403", code)
	}
	if writer.calls != 0 {
		t.Errorf("writer must not be called on scope reject")
	}
}

// A foreign/absent entity → 404, no write.
func TestPatchEntityConfig_EntityNotFound(t *testing.T) {
	writer := &fakeEntityWriter{}
	h := newEntityWriteHandler(writer, false)
	q := "?entity_type=lease&entity_id=" + domain.NewID().String()
	code, _ := doPatchEntityConfig(t, h, q, `{"key":"billing.payment_schedule.due_day","value":7}`)
	if code != http.StatusNotFound {
		t.Fatalf("status=%d, want 404", code)
	}
	if writer.calls != 0 {
		t.Errorf("writer must not be called when entity missing")
	}
}

// fakeProfiles is a regulatoryProfileReader stub for the per-layer country reads.
type fakeProfiles struct {
	list []domain.RegulatoryProfile
	one  *domain.RegulatoryProfile
}

func (f fakeProfiles) List(context.Context) ([]domain.RegulatoryProfile, error) { return f.list, nil }
func (f fakeProfiles) GetMostSpecificByCountry(context.Context, string) (*domain.RegulatoryProfile, error) {
	return f.one, nil
}

func doGetJSON(t *testing.T, fn func(*gin.Context), path string) map[string]any {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, path, nil)
	c.Set("tenant_id", domain.NewID())
	fn(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	var env map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return env["data"].(map[string]any)
}

// GET /admin/config/platform returns every registry knob at its default, tagged
// platform, plus the L0 fee catalog composite.
func TestGetConfigPlatform(t *testing.T) {
	h := &CustomizationsHandler{platform: tenantDomain.DefaultFeeCatalog()}
	d := doGetJSON(t, h.GetConfigPlatform, "/api/v1/admin/config/platform")

	if d["layer"] != "platform" {
		t.Fatalf("layer = %v, want platform", d["layer"])
	}
	knobs := d["knobs"].([]any)
	if len(knobs) != len(customizations.Registry()) {
		t.Fatalf("knobs = %d, want %d (full registry)", len(knobs), len(customizations.Registry()))
	}
	for _, raw := range knobs {
		if lvl := raw.(map[string]any)["level"]; lvl != "platform" {
			t.Fatalf("knob level = %v, want platform", lvl)
		}
	}
	comps := d["composites"].([]any)
	if len(comps) != 1 {
		t.Fatalf("composites = %d, want 1", len(comps))
	}
	if comps[0].(map[string]any)["key"] != "billing.fee_catalog" {
		t.Fatalf("composite key = %v", comps[0].(map[string]any)["key"])
	}
}

// GET /admin/config/countries/:code maps the pack's config.defaults to country-
// tagged knobs + the L1 fee catalog composite.
func TestGetConfigCountry(t *testing.T) {
	defaults := `{"currency":"XOF","invoice_tax_line":"hidden","payment_profile":{"basis":"advance","first_payment":{"deposit_months":2,"fee_codes":["agency_fee"]}},"fee_catalog":[{"code":"agency_fee","default_kind":"percent_of_base","default_amount":"10000","currency":"XOF","translations":{"fr":"honoraires"}}]}`
	h := &CustomizationsHandler{
		profiles: fakeProfiles{one: &domain.RegulatoryProfile{
			ID: "cote_d_ivoire", Name: "Côte d'Ivoire", Region: "west_africa", Countries: []string{"CI"}, IsActive: true,
			Config: domain.RegulatoryProfileConfig{Defaults: json.RawMessage(defaults)},
		}},
	}
	d := doGetJSON(t, func(c *gin.Context) { c.Params = gin.Params{{Key: "code", Value: "CI"}}; h.GetConfigCountry(c) }, "/api/v1/admin/config/countries/CI")

	if d["layer"] != "country" || d["country"] != "CI" {
		t.Fatalf("layer/country = %v/%v", d["layer"], d["country"])
	}
	byKey := map[string]any{}
	for _, raw := range d["knobs"].([]any) {
		k := raw.(map[string]any)
		if k["level"] != "country" {
			t.Fatalf("knob %v level = %v, want country", k["key"], k["level"])
		}
		byKey[k["key"].(string)] = k["value"]
	}
	if byKey["localization.default_currency"] != "XOF" || byKey["billing.invoice.tax_line_mode"] != "hidden" {
		t.Fatalf("expected currency/tax knobs from pack, got %v", byKey)
	}
	comp := d["composites"].([]any)[0].(map[string]any)
	e := comp["entries"].([]any)[0].(map[string]any)
	if e["code"] != "agency_fee" || e["level"] != "country" || e["in_first_payment"] != true {
		t.Fatalf("fee entry = %v, want agency_fee/country/in_first_payment", e)
	}
}

func doGetConfigEffective(t *testing.T, h *CustomizationsHandler) map[string]map[string]any {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/customizations/config/effective", nil)
	c.Set("tenant_id", domain.NewID())

	h.GetConfigEffective(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	var env map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v; body=%s", err, w.Body.String())
	}
	data := env["data"].(map[string]any)
	knobs := data["knobs"].([]any)

	byKey := make(map[string]map[string]any, len(knobs))
	for _, raw := range knobs {
		k := raw.(map[string]any)
		byKey[k["key"].(string)] = k
	}
	if len(byKey) != len(customizations.Registry()) {
		t.Fatalf("returned %d distinct knobs, want %d (full registry)", len(byKey), len(customizations.Registry()))
	}
	return byKey
}

// Empty tenant + empty pack → every knob resolves to the platform layer
// (inherited) with the registry default value.
func TestGetConfigEffective_AllPlatformWhenNothingOverridden(t *testing.T) {
	h := &CustomizationsHandler{tenant: fakeTenantReader{}, pack: fakePackReader{}}
	byKey := doGetConfigEffective(t, h)

	for key, k := range byKey {
		if lvl := k["level"].(string); lvl != "platform" {
			t.Errorf("knob %s level = %q, want platform", key, lvl)
		}
		if org := k["origin"].(string); org != "inherited" {
			t.Errorf("knob %s origin = %q, want inherited", key, org)
		}
	}

	// Spot-check a couple of registry defaults flow through.
	if v := byKey["billing.payment_schedule.billing_basis"]["value"]; v != "advance" {
		t.Errorf("basis value = %v, want advance", v)
	}
	if v := byKey["billing.first_payment.security_deposit_months"]["value"]; v != float64(2) {
		t.Errorf("deposit_months value = %v, want 2 (synced to runtime default)", v)
	}
	if v := byKey["statements.owner.attribution_basis"]["value"]; v != "clearance" {
		t.Errorf("attribution value = %v, want clearance", v)
	}
}

// A tenant override wins (level=tenant, origin=custom); a country-pack value
// without a tenant override resolves to the country layer (still inherited).
func TestGetConfigEffective_TenantAndCountryLayers(t *testing.T) {
	h := &CustomizationsHandler{
		tenant: fakeTenantReader{
			// Tenant overrides basis; leaves frequency to the pack.
			ld: tenantDomain.LeaseDefaults{
				PaymentProfile: &tenantDomain.PaymentProfileSnapshot{Basis: "arrears"},
			},
			settings: tenantDomain.TenantSettings{
				Accounting: tenantDomain.AccountingSettings{OwnerStatementAttributionMode: "deposit"},
			},
		},
		pack: fakePackReader{
			profile: &tenantDomain.PaymentProfileSnapshot{Basis: "advance", Frequency: "quarterly"},
		},
	}
	byKey := doGetConfigEffective(t, h)

	// Tenant override.
	if got := byKey["billing.payment_schedule.billing_basis"]; got["level"] != "tenant" || got["value"] != "arrears" || got["origin"] != "custom" {
		t.Errorf("basis = %+v, want level=tenant value=arrears origin=custom", got)
	}
	// Country pack, no tenant override.
	if got := byKey["billing.payment_schedule.frequency"]; got["level"] != "country" || got["value"] != "quarterly" || got["origin"] != "inherited" {
		t.Errorf("frequency = %+v, want level=country value=quarterly origin=inherited", got)
	}
	// Non-payment-profile tenant override.
	if got := byKey["statements.owner.attribution_basis"]; got["level"] != "tenant" || got["value"] != "deposit" || got["origin"] != "custom" {
		t.Errorf("attribution = %+v, want level=tenant value=deposit origin=custom", got)
	}
}

// ─── Admin cross-tenant effective read ──────────────────────────────────────────

func TestGetConfigEffectiveAdmin_RequiresTenantID(t *testing.T) {
	h := &CustomizationsHandler{tenant: fakeTenantReader{}, pack: fakePackReader{}}
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/config/effective", nil)

	h.GetConfigEffectiveAdmin(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (missing tenant_id); body=%s", w.Code, w.Body.String())
	}
}

func TestGetConfigEffectiveAdmin_RejectsInvalidTenantID(t *testing.T) {
	h := &CustomizationsHandler{tenant: fakeTenantReader{}, pack: fakePackReader{}}
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/config/effective?tenant_id=not-a-uuid", nil)

	h.GetConfigEffectiveAdmin(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (invalid tenant_id); body=%s", w.Code, w.Body.String())
	}
}

func TestGetConfigEffectiveAdmin_ResolvesForTargetTenant(t *testing.T) {
	h := &CustomizationsHandler{
		tenant: fakeTenantReader{
			settings: tenantDomain.TenantSettings{
				Accounting: tenantDomain.AccountingSettings{OwnerStatementAttributionMode: "deposit"},
			},
		},
		pack: fakePackReader{},
	}
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/config/effective?tenant_id="+domain.NewID().String(), nil)

	h.GetConfigEffectiveAdmin(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	var env map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v; body=%s", err, w.Body.String())
	}
	knobs := env["data"].(map[string]any)["knobs"].([]any)
	if len(knobs) != len(customizations.Registry()) {
		t.Fatalf("returned %d knobs, want %d", len(knobs), len(customizations.Registry()))
	}
	for _, raw := range knobs {
		k := raw.(map[string]any)
		if k["key"] == "statements.owner.attribution_basis" {
			if k["level"] != "tenant" || k["value"] != "deposit" {
				t.Errorf("attribution = %+v, want level=tenant value=deposit", k)
			}
		}
	}
}
