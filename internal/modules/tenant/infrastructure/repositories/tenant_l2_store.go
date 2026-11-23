package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	sharedInfraRepos "maagi/internal/shared/infrastructure/repositories"
)

// tenant_l2_store.go — CFG.3 L2 kv store wiring on the tenant repository: the
// store-enabled constructor and the raw-blob reader the decomposition uses. Keeps the
// L2-store concern cohesive and out of the god-file tenant_repository.go. The read
// overlay lives in getSettings (tenant_repository.go), the dual-write + echo
// suppression + decomposition logic in config_knob_apply.go.

// NewSqlcTenantRepositoryWithL2Store creates the repository with the L2 kv store ON
// (CFG.5c+3c): getSettings reads config.tenant_settings as the sole source, FindByID
// hydrates the aggregate from it, and all settings writes go to the store. The concrete
// store also carries the version history/rollback (CFG.5b).
func NewSqlcTenantRepositoryWithL2Store(pool *pgxpool.Pool, store customizations.TenantConfigStore) *SqlcTenantRepository {
	r := &SqlcTenantRepository{pool: pool, l2Store: true}
	if store != nil {
		r.l2Writer = store
		r.l2Reader = store
		// The concrete store also carries the CFG.5b version history/rollback that
		// ListSettingsVersions / RollbackSettings repoint onto (CFG.5c).
		if cs, ok := store.(*sharedInfraRepos.PostgresTenantConfigStore); ok {
			r.l2VersionStore = cs
		}
	}
	return r
}

// GetPaymentMethodCatalogOverride returns the tenant's L2 payment-method catalog
// override, overlay-aware (reads getSettings, so the config.tenant_settings store wins
// over the blob — CFG.3 #4). Empty (nil) when the tenant has no override. The financial
// module's L2 adapter prefers this over FindByID so the store value survives the 3c drop.
func (r *SqlcTenantRepository) GetPaymentMethodCatalogOverride(ctx context.Context, tenantID domain.ID) ([]customizations.PaymentMethodDef, error) {
	settings, err := r.getSettings(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get payment_method_catalog for tenant %s: %w", tenantID, err)
	}
	return settings.PaymentMethodCatalog, nil
}

// mutateAndDualWriteComposite is the composite analogue of ApplyConfigKnobs for the
// dedicated typed endpoints (CFG.3b): it runs the blob mutator (mutateSettings) and,
// when the L2 store is enabled, mirrors `value` into config.tenant_settings under
// canonicalKey — both in one tenant tx (each InTenantTx enlists). Blob-only when the
// store is disabled. suppressEcho converts a value equal to the key's L0 registry
// default into a CLEAR (re-inherit) — set it ONLY when the registry default is the
// real inherited floor; pass false when an explicit value (e.g. a tri-state bool whose
// L0 floor is an env flag, not the registry default) must always be stored.
func (r *SqlcTenantRepository) mutateAndDualWriteComposite(ctx context.Context, tenantID domain.ID, label, canonicalKey string, value any, suppressEcho bool) error {
	// CFG.5c+3c: store-only — the organizations.settings blob is gone, so the composite is
	// written straight to config.tenant_settings under canonicalKey (one version row).
	if r.l2Writer == nil {
		return fmt.Errorf("tenant config write requires the L2 store (key %s, tenant %s)", canonicalKey, tenantID)
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	write := customizations.ConfigKnobWrite{Key: canonicalKey, Value: raw}
	if suppressEcho && isEchoOfL0Default(canonicalKey, raw) {
		write.Value = json.RawMessage("null") // clear → re-inherit (don't persist an echo)
	}
	reason := label
	if rr := database.ChangeReasonFromContext(ctx); rr != "" {
		reason = rr
	}
	return r.l2Writer.ApplyTenantOverrides(ctx, tenantID, userIDFromCtx(ctx), reason, []customizations.ConfigKnobWrite{write})
}

// UpdateDisbursementClearanceGateEnabled writes the tenant's per-org override for the
// owner-disbursement clearance gate (CFG.3 #5). Dual-writes blob +
// config.tenant_settings["disbursements.require_funds_clearance"]. suppressEcho=false —
// the override is a tri-state *bool whose L0 floor is the ENV feature flag, not the
// registry default, so an explicit false ("force off") is a real override and must
// always be stored (still resolves after the blob drop, 3c).
func (r *SqlcTenantRepository) UpdateDisbursementClearanceGateEnabled(ctx context.Context, tenantID domain.ID, enabled bool) error {
	return r.mutateAndDualWriteComposite(ctx, tenantID, "disbursement_clearance_gate_enabled", "disbursements.require_funds_clearance", enabled, false)
}

// UpdateControlCenterClose writes the tenant's per-agency override for the Control
// Center month-end-close checklist (CFG.3 composite #6). Dual-writes blob +
// config.tenant_settings["accounting.period_close.policy"]. suppressEcho=true: the
// registry default {} is the real inherited floor (enabled=true, all tasks). The handler
// merges onto the current override before calling this (full-replace semantics).
func (r *SqlcTenantRepository) UpdateControlCenterClose(ctx context.Context, tenantID domain.ID, config tenantDomain.ControlCenterCloseConfig) error {
	return r.mutateAndDualWriteComposite(ctx, tenantID, "control_center_close", "accounting.period_close.policy", config, true)
}
