package repositories

// tenant_repository_settings.go — the tenant (L2) settings read/write/version path.
// CFG.5c+3c: the organizations.settings blob was dropped, so these source the tenant's
// settings SOLELY from the config.tenant_settings store (read overlay, store-only writes,
// diff-based mutation, and the version history/rollback repointed onto
// config.tenant_settings_versions). Split from tenant_repository.go to keep that file under
// the god-file size budget (WS C).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// --- settings helpers -------------------------------------------------------

// getSettings loads and decodes the tenant's settings JSONB, scoped to the
// given tenant id. Propagates pgx.ErrNoRows so callers can apply their default.
// GetSettings returns the tenant's raw L2 settings blob (no layer resolution).
// A missing tenant row is not an error — it means "no tenant-level opinion", so
// the zero-value TenantSettings is returned. Used by the effective-config read
// to determine, per knob, whether the winning layer is the tenant override (L2)
// or an inherited default, without re-deriving the already-resolved value.
func (r *SqlcTenantRepository) GetSettings(ctx context.Context, tenantID domain.ID) (tenantDomain.TenantSettings, error) {
	settings, err := r.getSettings(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return tenantDomain.TenantSettings{}, nil
	}
	return settings, err
}

// getSettings builds the tenant's L2 settings SOLELY from the config.tenant_settings
// overlay (CFG.5c+3c: the organizations.settings blob was dropped). Starts from the zero
// value and applies each stored override via the canonical-key mapper; an absent store row
// yields the zero value (every field at its L0 floor). Returns the zero value (no error)
// when the store is disabled.
func (r *SqlcTenantRepository) getSettings(ctx context.Context, tenantID domain.ID) (tenantDomain.TenantSettings, error) {
	var settings tenantDomain.TenantSettings
	if !r.l2Store {
		return settings, nil
	}
	role := database.UserRoleFromContext(ctx)
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		return overlayTenantConfigOnTx(ctx, tx, tenantID, &settings)
	})
	return settings, err
}

// mutateSettings applies a per-field mutation to the tenant's settings and persists the
// DIFF to the config.tenant_settings store (CFG.5c+3c: store-only, the blob is gone). It
// loads the current overlay, applies mutate to a copy, reverse-maps both to canonical
// override maps, and writes only what changed — a changed/new key is SET (echo of the L0
// default → cleared, re-inherit), a key the mutation removed is CLEARED. The store appends
// one version row for the batch. Requires the L2 store (a store-less repo is read-only).
func (r *SqlcTenantRepository) mutateSettings(ctx context.Context, tenantID domain.ID, field string, mutate func(*tenantDomain.TenantSettings)) error {
	if r.l2Writer == nil {
		return fmt.Errorf("tenant settings write requires the L2 store (field %s, tenant %s)", field, tenantID)
	}
	role := database.UserRoleFromContext(ctx)
	reason := field
	if cr := database.ChangeReasonFromContext(ctx); cr != "" {
		reason = cr
	}
	return database.InTenantTx(ctx, r.pool, tenantID.String(), role, func(ctx context.Context, tx pgx.Tx) error {
		var current tenantDomain.TenantSettings
		if e := overlayTenantConfigOnTx(ctx, tx, tenantID, &current); e != nil {
			return e
		}
		updated := current
		mutate(&updated)
		writes := diffSettingsToWrites(&current, &updated)
		if len(writes) == 0 {
			return nil // no net change → no write, no version
		}
		return r.l2Writer.ApplyTenantOverrides(ctx, tenantID, userIDFromCtx(ctx), reason, writes)
	})
}

// syncSettingsToStore persists the aggregate's Settings into the config.tenant_settings
// store on Create/Update (CFG.5c+3c). Set-only + echo-suppressed + diff-guarded: it SETS
// the tenant's real (non-default) overrides and skips any that already match the store, so
// an unchanged save writes nothing (no version spam) and a zero-value Settings is a no-op
// (a non-settings Update never clears the store — targeted clears go through the per-field
// updaters / PATCH /config). No-op when the store is disabled.
func (r *SqlcTenantRepository) syncSettingsToStore(ctx context.Context, tenantID domain.ID, settings tenantDomain.TenantSettings) error {
	if r.l2Writer == nil {
		return nil
	}
	var current map[string]json.RawMessage
	if r.l2Reader != nil {
		ov, err := r.l2Reader.GetTenantOverrides(ctx, tenantID)
		if err != nil {
			return err
		}
		current = ov.Overrides
	}
	var writes []customizations.ConfigKnobWrite
	for _, w := range tenantSettingsOverrides(&settings) {
		if isEchoOfL0Default(w.Key, w.Value) {
			continue // echo of the L0 default → don't store (re-inherit)
		}
		if cur, had := current[customizations.CanonicalKey(w.Key)]; had && rawCanonEqual(cur, w.Value) {
			continue // unchanged → skip (no version spam)
		}
		writes = append(writes, w)
	}
	if len(writes) == 0 {
		return nil
	}
	reason := "tenant settings"
	if cr := database.ChangeReasonFromContext(ctx); cr != "" {
		reason = cr
	}
	return r.l2Writer.ApplyTenantOverrides(ctx, tenantID, userIDFromCtx(ctx), reason, writes)
}

// diffSettingsToWrites computes the canonical override writes to turn old into new: a
// key present in new and changed/absent in old is SET (an echo of the L0 default becomes a
// CLEAR so the tenant re-inherits); a key present in old but gone from new is CLEARED.
func diffSettingsToWrites(old, updated *tenantDomain.TenantSettings) []customizations.ConfigKnobWrite {
	oldMap := overridesMap(old)
	newMap := overridesMap(updated)
	var writes []customizations.ConfigKnobWrite
	for k, v := range newMap {
		if prev, had := oldMap[k]; had && rawCanonEqual(prev, v) {
			continue // unchanged
		}
		if isEchoOfL0Default(k, v) {
			writes = append(writes, customizations.ConfigKnobWrite{Key: k, Value: json.RawMessage("null")})
			continue
		}
		writes = append(writes, customizations.ConfigKnobWrite{Key: k, Value: v})
	}
	for k := range oldMap {
		if _, still := newMap[k]; !still {
			writes = append(writes, customizations.ConfigKnobWrite{Key: k, Value: json.RawMessage("null")})
		}
	}
	return writes
}

// overridesMap reverse-maps a settings struct to its canonical override map (key → raw).
func overridesMap(s *tenantDomain.TenantSettings) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	for _, w := range tenantSettingsOverrides(s) {
		out[customizations.CanonicalKey(w.Key)] = w.Value
	}
	return out
}

// rawCanonEqual reports whether two raw JSON values are the same, independent of key order
// and numeric spelling. false on any decode error (never treat uncertainty as equal).
func rawCanonEqual(a, b json.RawMessage) bool {
	ac, ok := canonicalJSON(a)
	if !ok {
		return false
	}
	bc, ok := canonicalJSON(b)
	if !ok {
		return false
	}
	return ac == bc
}

// userIDFromCtx resolves the acting user's id from the context (set by write
// handlers that attribute changes), or nil when absent/unparseable.
func userIDFromCtx(ctx context.Context) *domain.ID {
	raw := database.UserIDFromContext(ctx)
	if raw == "" {
		return nil
	}
	id, err := domain.ParseID(raw)
	if err != nil {
		return nil
	}
	return &id
}

// ListSettingsVersions returns a tenant's settings version history, newest first —
// repointed onto config.tenant_settings_versions (CFG.5b/5c) after the legacy
// tenant.tenant_settings_versions table was dropped. Each snapshot is the tenant's
// canonical-key override map at that version (the intended post-consolidation shape).
func (r *SqlcTenantRepository) ListSettingsVersions(ctx context.Context, tenantID domain.ID) ([]tenantDomain.TenantSettingsVersion, error) {
	if r.l2VersionStore == nil {
		return nil, nil // store disabled → no history
	}
	rows, err := r.l2VersionStore.ListTenantConfigVersions(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	out := make([]tenantDomain.TenantSettingsVersion, 0, len(rows))
	for _, row := range rows {
		out = append(out, tenantDomain.TenantSettingsVersion{
			TenantID:       tenantID,
			Version:        row.Version,
			Settings:       append([]byte(nil), row.Snapshot...),
			ChangedBy:      row.ChangedBy,
			Reason:         row.Reason,
			ChangeKind:     row.ChangeKind,
			RolledBackFrom: row.RolledBackFrom,
			CreatedAt:      row.CreatedAt,
		})
	}
	return out, nil
}

// RollbackSettings restores a prior settings version — repointed onto
// config.tenant_settings_versions (CFG.5b/5c). Maps the store's not-found error to the
// domain not-found the handler translates to HTTP 404.
func (r *SqlcTenantRepository) RollbackSettings(ctx context.Context, tenantID domain.ID, toVersion int, changedBy *domain.ID, reason string) error {
	if r.l2VersionStore == nil {
		return fmt.Errorf("tenant settings versioning requires the L2 store (tenant %s)", tenantID)
	}
	if reason == "" {
		reason = fmt.Sprintf("rollback to v%d", toVersion)
	}
	_, err := r.l2VersionStore.RollbackTenantConfig(ctx, tenantID, toVersion, changedBy, reason)
	if errors.Is(err, customizations.ErrConfigVersionNotFound) {
		return fmt.Errorf("%w: tenant %s settings v%d", domain.ErrNotFound, tenantID, toVersion)
	}
	return err
}
