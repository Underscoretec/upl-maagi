//go:build integration

package sharedcfg

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tenantDomain "maagi/internal/modules/tenant/domain"
	tenantInfra "maagi/internal/modules/tenant/infrastructure"
	tenantRepos "maagi/internal/modules/tenant/infrastructure/repositories"
	reportingRepos "maagi/internal/modules/reporting/infrastructure/repositories"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// tenant_config_overlay_test.go — CFG.5c+3c. The organizations.settings blob was dropped, so
// config.tenant_settings (the kv store) is the SOLE source for a tenant's L2 config:
// getSettings reads the store overlay on a zero base, the per-key accessors read it, and the
// typed composite endpoints write it (one version row per write). These tests prove the
// store-only read/write/overlay behaviour.

// TestTenantConfig_StoreIsSoleSource proves getSettings builds entirely from the store: a
// store override is reflected, and a store-less repo (no L2 store) returns the zero value.
func TestTenantConfig_StoreIsSoleSource(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())

	overlayRepo := tenantRepos.NewSqlcTenantRepositoryWithL2Store(pool, store)
	plainRepo := tenantRepos.NewSqlcTenantRepository(pool) // store OFF → read-only, zero settings

	// No store row → zero value (every field at its L0 floor).
	got, err := overlayRepo.GetSettings(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, "", got.Currency, "no store row → unset (L0 floor applied by the resolver)")

	// Store override is reflected.
	require.NoError(t, store.ApplyTenantOverrides(ctx, tenant, &tenant, "override currency", []customizations.ConfigKnobWrite{
		{Key: "localization.default_currency", Value: json.RawMessage(`"GHS"`)},
	}))
	got, err = overlayRepo.GetSettings(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, "GHS", got.Currency, "store override is the sole source")

	// A store-less repo returns the zero value (it never reads the store).
	got, err = plainRepo.GetSettings(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, "", got.Currency, "store-less repo returns zero settings")
}

// TestTenantConfig_ConfigKnobWrite proves ApplyConfigKnobs writes config.tenant_settings
// (one version row for the batch) and getSettings reflects it.
func TestTenantConfig_ConfigKnobWrite(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())

	repo := tenantRepos.NewSqlcTenantRepositoryWithL2Store(pool, store)

	require.NoError(t, repo.ApplyConfigKnobs(ctx, tenant, "set currency", []tenantDomain.ConfigKnobWrite{
		{Key: "localization.default_currency", Value: json.RawMessage(`"GHS"`)},
	}))

	ov, err := store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	assert.JSONEq(t, `"GHS"`, string(mustGetTenant(t, ov, "localization.default_currency")), "store written")
	assert.Equal(t, 1, ov.Version)

	got, err := repo.GetSettings(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, "GHS", got.Currency)
}

// TestTenantConfig_EchoSuppression proves a write equal to the L0 registry default is NOT
// persisted (re-inherits), a non-default value is, and overwriting a stored value with the
// default clears the store key. getSettings returns the unset (zero) value when nothing is
// stored — the resolver applies the L0 floor downstream.
func TestTenantConfig_EchoSuppression(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	repo := tenantRepos.NewSqlcTenantRepositoryWithL2Store(pool, store)

	const key = "statements.owner.attribution_basis" // L0 default = "clearance"

	// 1) Echo write (== L0 default) → NOT stored (no row created).
	require.NoError(t, repo.ApplyConfigKnobs(ctx, tenant, "echo", []tenantDomain.ConfigKnobWrite{
		{Key: key, Value: json.RawMessage(`"clearance"`)},
	}))
	ov, err := store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	_, present := ov.Get(key)
	assert.False(t, present, "echo value must not be stored")
	assert.Equal(t, 0, ov.Version, "no store row created for an all-echo write")
	got, err := repo.GetSettings(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, "", got.Accounting.OwnerStatementAttributionMode, "unset → zero (resolver floors to clearance)")

	// 2) Non-default write → stored.
	require.NoError(t, repo.ApplyConfigKnobs(ctx, tenant, "override", []tenantDomain.ConfigKnobWrite{
		{Key: key, Value: json.RawMessage(`"deposit"`)},
	}))
	ov, err = store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	assert.JSONEq(t, `"deposit"`, string(mustGetTenant(t, ov, key)), "non-default stored")
	got, err = repo.GetSettings(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, "deposit", got.Accounting.OwnerStatementAttributionMode)

	// 3) Overwrite with the default → store key cleared (re-inherit).
	require.NoError(t, repo.ApplyConfigKnobs(ctx, tenant, "reset", []tenantDomain.ConfigKnobWrite{
		{Key: key, Value: json.RawMessage(`"clearance"`)},
	}))
	ov, err = store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	_, present = ov.Get(key)
	assert.False(t, present, "reset-to-default clears the store key")
}

// TestTenantConfig_TemporalEnabled_Homed proves the Temporal dispatch toggle is homed to
// config.tenant_settings["workflows.temporal.enabled"] (tri-state *bool): an explicit opt-out
// (false) is stored + wins in getSettings, and writing the default (true) is echo-suppressed.
func TestTenantConfig_TemporalEnabled_Homed(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	repo := tenantRepos.NewSqlcTenantRepositoryWithL2Store(pool, store)

	// Opt-OUT (false) stored via the dual-write path.
	require.NoError(t, repo.UpdateTemporalEnabled(ctx, tenant, false))
	ov, err := store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	assert.JSONEq(t, `false`, string(mustGetTenant(t, ov, "workflows.temporal.enabled")), "opt-out false stored")
	got, err := repo.GetSettings(ctx, tenant)
	require.NoError(t, err)
	require.NotNil(t, got.TemporalEnabled)
	assert.False(t, *got.TemporalEnabled, "store opt-out wins in getSettings")

	// Writing the default (true) is echo-suppressed → store key cleared (re-inherit).
	require.NoError(t, repo.UpdateTemporalEnabled(ctx, tenant, true))
	ov, err = store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	if _, present := ov.Get("workflows.temporal.enabled"); present {
		t.Error("writing the default (true) must clear the store key (echo-suppressed)")
	}
}

// TestTenantConfig_WorkflowStageOverrides_Homed proves the TenantWorkflowSettingsProvider
// writes + reads workflow stage overrides from config.tenant_settings["workflows.stage_overrides"].
func TestTenantConfig_WorkflowStageOverrides_Homed(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	provider := tenantInfra.NewTenantWorkflowSettingsProvider(pool)

	ovr := &sharedDomain.TenantWorkflowOverrides{EnabledStages: map[string]bool{"inspection": false}}
	require.NoError(t, provider.SaveWorkflowOverrides(ctx, tenant, "lease_onboarding", ovr))

	// Written to the L2 store.
	to, err := store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	_, present := to.Get("workflows.stage_overrides")
	assert.True(t, present, "workflow overrides written to the L2 store")

	// Provider reads it back from the store.
	got, err := provider.GetWorkflowOverrides(ctx, tenant, "lease_onboarding")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.False(t, got.EnabledStages["inspection"])
}

// TestTenantConfig_Features_Homed proves the plan-derived feature map is homed to
// config.tenant_settings["features.flags"] and getSettings overlays it.
func TestTenantConfig_Features_Homed(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	repo := tenantRepos.NewSqlcTenantRepositoryWithL2Store(pool, store)

	require.NoError(t, store.ApplyTenantOverrides(ctx, tenant, &tenant, "features", []customizations.ConfigKnobWrite{
		{Key: "features.flags", Value: json.RawMessage(`{"advanced_reporting":true,"api_access":true}`)},
	}))

	got, err := repo.GetSettings(ctx, tenant)
	require.NoError(t, err)
	assert.True(t, got.Features["advanced_reporting"], "getSettings overlays features from the store")
	assert.True(t, got.Features["api_access"])
}

// TestTenantConfig_FeeCatalog_Homed proves the tenant fee catalog is homed to
// config.tenant_settings["billing.fee_catalog"] (CFG.5c+3c) and getSettings overlays it onto
// LeaseDefaults.FeeCatalog — the FeeCatalogResolver's L2 source.
func TestTenantConfig_FeeCatalog_Homed(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	repo := tenantRepos.NewSqlcTenantRepositoryWithL2Store(pool, store)

	require.NoError(t, store.ApplyTenantOverrides(ctx, tenant, &tenant, "fee catalog", []customizations.ConfigKnobWrite{
		{Key: "billing.fee_catalog", Value: json.RawMessage(
			`[{"code":"agency_fee","translations":{"en":"Agency fee"},"default_amount":"50000","currency":"XOF","default_kind":"fixed"}]`)},
	}))

	got, err := repo.GetSettings(ctx, tenant)
	require.NoError(t, err)
	require.Len(t, got.LeaseDefaults.FeeCatalog, 1, "getSettings overlays the fee catalog from the store")
	assert.Equal(t, "agency_fee", got.LeaseDefaults.FeeCatalog[0].Code)
	assert.Equal(t, "50000", got.LeaseDefaults.FeeCatalog[0].DefaultAmount)
}

// TestTenantConfig_AccessorsStoreBacked proves the per-key accessors (GetTenantCurrency /
// GetRegulatoryProfile / GetRenterPaymentPolicy) read from the store.
func TestTenantConfig_AccessorsStoreBacked(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	repo := tenantRepos.NewSqlcTenantRepositoryWithL2Store(pool, store)

	require.NoError(t, store.ApplyTenantOverrides(ctx, tenant, &tenant, "overrides", []customizations.ConfigKnobWrite{
		{Key: "localization.default_currency", Value: json.RawMessage(`"GHS"`)},
		{Key: "compliance.regulatory_profile", Value: json.RawMessage(`"europe"`)},
		{Key: "payments.collection.allow_partial_payments", Value: json.RawMessage(`false`)},
	}))

	cur, err := repo.GetTenantCurrency(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, "GHS", cur, "currency accessor reads the store")

	rp, err := repo.GetRegulatoryProfile(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, "europe", rp, "regulatory-profile accessor reads the store")

	allowPartial, _, err := repo.GetRenterPaymentPolicy(ctx, tenant)
	require.NoError(t, err)
	assert.False(t, allowPartial, "renter-payment accessor reads the store")
}

// TestTenantConfig_CompositeControlCenterClose proves the CFG.3 composite #6 pattern: the
// dedicated UpdateControlCenterClose writes config.tenant_settings["accounting.period_close.policy"],
// the reporting direct-SQL reader reads it, and a reset-to-default echo-suppresses (clears the key).
func TestTenantConfig_CompositeControlCenterClose(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	repo := tenantRepos.NewSqlcTenantRepositoryWithL2Store(pool, store)

	disabled := false
	require.NoError(t, repo.UpdateControlCenterClose(ctx, tenant, tenantDomain.ControlCenterCloseConfig{
		Enabled:  &disabled,
		TaskKeys: []string{"receipts_reconciled"},
	}))

	// a) Store got the composite under the canonical key.
	ov, err := store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	assert.JSONEq(t, `{"enabled":false,"task_keys":["receipts_reconciled"]}`,
		string(mustGetTenant(t, ov, "accounting.period_close.policy")), "composite stored")

	// b) The reporting direct-SQL reader reads the store value.
	cfg, err := reportingRepos.NewPgxCloseConfigReader(pool).GetCloseConfig(ctx, tenant)
	require.NoError(t, err)
	assert.False(t, cfg.Enabled, "reader sees store enabled=false")
	assert.Equal(t, []string{"receipts_reconciled"}, cfg.TaskKeys, "reader sees store task_keys")

	// c) Reset to the default ({}) → echo-suppressed: store key cleared.
	require.NoError(t, repo.UpdateControlCenterClose(ctx, tenant, tenantDomain.ControlCenterCloseConfig{}))
	ov, err = store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	if _, present := ov.Get("accounting.period_close.policy"); present {
		t.Error("reset-to-default must clear the store key (echo suppression)")
	}
}

// TestTenantConfig_GateNoEchoSuppress proves CFG.3 #5: the disbursement funds-clearance gate
// does NOT echo-suppress, so an explicit false ("force off") is stored (its L0 floor is the
// env flag, not the registry default false).
func TestTenantConfig_GateNoEchoSuppress(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	repo := tenantRepos.NewSqlcTenantRepositoryWithL2Store(pool, store)

	require.NoError(t, repo.UpdateDisbursementClearanceGateEnabled(ctx, tenant, true))
	ov, err := store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	assert.JSONEq(t, `true`, string(mustGetTenant(t, ov, "disbursements.require_funds_clearance")), "true stored")

	// EXPLICIT false must be stored (NOT echo-suppressed to a clear).
	require.NoError(t, repo.UpdateDisbursementClearanceGateEnabled(ctx, tenant, false))
	ov, err = store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	v, present := ov.Get("disbursements.require_funds_clearance")
	require.True(t, present, "explicit false must be stored (no echo suppression for the gate)")
	assert.JSONEq(t, `false`, string(v))

	// The gate provider's read resolves the store override.
	var resolved *bool
	require.NoError(t, database.RunInTenantTx(context.Background(), pool, tenant.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx,
				`SELECT (overrides->>'disbursements.require_funds_clearance')::bool FROM config.tenant_settings WHERE tenant_id = $1::uuid`,
				tenant.UUID()).Scan(&resolved)
		}))
	require.NotNil(t, resolved)
	assert.False(t, *resolved, "store resolves the override (false)")
}

// TestTenantConfig_CompositeMoveInspectionTemplate proves CFG.3 composite #2: the dedicated
// UpdateMoveInspectionTemplate writes the store, and the overlay-aware
// GetMoveInspectionTemplateOverride (via getSettings) reads it.
func TestTenantConfig_CompositeMoveInspectionTemplate(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	repo := tenantRepos.NewSqlcTenantRepositoryWithL2Store(pool, store)

	tpl := customizations.MoveInspectionTemplate{
		Rooms: []customizations.InspectionRoom{
			{Key: "living_room", Items: []customizations.InspectionItem{{Key: "walls"}}},
		},
	}
	require.False(t, tpl.IsEmptyOverride(), "fixture is a real override")
	require.NoError(t, repo.UpdateMoveInspectionTemplate(ctx, tenant, tpl))

	ov, err := store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	raw, present := ov.Get("inspections.move_in.templates")
	require.True(t, present, "override stored")
	var stored customizations.MoveInspectionTemplate
	require.NoError(t, json.Unmarshal(raw, &stored))
	require.Len(t, stored.Rooms, 1)
	assert.Equal(t, "living_room", stored.Rooms[0].Key)

	got, err := repo.GetMoveInspectionTemplateOverride(ctx, tenant)
	require.NoError(t, err)
	require.Len(t, got.Rooms, 1)
	assert.Equal(t, "living_room", got.Rooms[0].Key, "reader reads the store override")
}

// TestTenantConfig_CompositeChargeSchedule proves CFG.3 composite #3: the dedicated
// UpdateChargeSchedule writes the store, and the overlay-aware GetChargeScheduleOverride reads it.
func TestTenantConfig_CompositeChargeSchedule(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	repo := tenantRepos.NewSqlcTenantRepositoryWithL2Store(pool, store)

	sched := customizations.ChargeSchedule{
		{Code: "repaint", Label: "Repaint"},
		{Code: "deep_clean", Label: "Deep Clean"},
	}
	require.NoError(t, repo.UpdateChargeSchedule(ctx, tenant, sched))

	ov, err := store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	raw, present := ov.Get("billing.charge_schedule")
	require.True(t, present, "barème stored")
	var stored customizations.ChargeSchedule
	require.NoError(t, json.Unmarshal(raw, &stored))
	require.Len(t, stored, 2)
	assert.Equal(t, "repaint", stored[0].Code)

	got, err := repo.GetChargeScheduleOverride(ctx, tenant)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "deep_clean", got[1].Code, "reader reads the store override")
}

// TestTenantConfig_CompositePaymentMethodCatalog proves CFG.3 composite #4: the dedicated
// UpdatePaymentMethodCatalog writes the store, and the overlay-aware
// GetPaymentMethodCatalogOverride reads it.
func TestTenantConfig_CompositePaymentMethodCatalog(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	repo := tenantRepos.NewSqlcTenantRepositoryWithL2Store(pool, store)

	catalog := []customizations.PaymentMethodDef{
		{Code: "wave", LabelEN: "Wave", LabelFR: "Wave", SortOrder: 10},
		{Code: "cash", LabelEN: "Cash", LabelFR: "Espèces", SortOrder: 20},
	}
	require.NoError(t, repo.UpdatePaymentMethodCatalog(ctx, tenant, catalog))

	ov, err := store.GetTenantOverrides(ctx, tenant)
	require.NoError(t, err)
	raw, present := ov.Get("payments.methods.available")
	require.True(t, present, "catalog stored")
	var stored []customizations.PaymentMethodDef
	require.NoError(t, json.Unmarshal(raw, &stored))
	require.Len(t, stored, 2)
	assert.Equal(t, "wave", stored[0].Code)

	got, err := repo.GetPaymentMethodCatalogOverride(ctx, tenant)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "cash", got[1].Code, "reader reads the store override")
}

// TestTenantConfig_SavedKnobsResolveInTheSnapshot proves a knob the agency saved
// reaches the override snapshot every resolver reads, including knobs with no
// typed passthrough (these used to be stored but never resolve).
func TestTenantConfig_SavedKnobsResolveInTheSnapshot(t *testing.T) {
	store, pool, tenant := newTenantStore(t)
	ctx := database.ContextWithTenant(context.Background(), tenant.String())
	repo := tenantRepos.NewSqlcTenantRepositoryWithL2Store(pool, store)

	require.NoError(t, repo.ApplyConfigKnobs(ctx, tenant, "agency choices", []tenantDomain.ConfigKnobWrite{
		{Key: "approvals.lease_terms.mode", Value: json.RawMessage(`"off"`)},
		{Key: "leasing.proforma_validity_days", Value: json.RawMessage(`30`)},
		{Key: "leasing.deposit_custody_default", Value: json.RawMessage(`"held_by_owner"`)},
	}))

	snap, err := repo.GetConfigLayerSnapshot(ctx, tenant)
	require.NoError(t, err)
	v, ok := snap.Override("approvals.lease_terms.mode")
	assert.True(t, ok)
	assert.Equal(t, "off", v)
	v, ok = snap.Override("leasing.proforma_validity_days")
	assert.True(t, ok)
	assert.EqualValues(t, 30, v)
	v, ok = snap.Override("leasing.deposit_custody_default")
	assert.True(t, ok)
	assert.Equal(t, "held_by_owner", v)
}
