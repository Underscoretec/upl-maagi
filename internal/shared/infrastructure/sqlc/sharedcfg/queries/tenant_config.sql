-- config.tenant_settings: L2 (tenant) override store (config consolidation CFG.3).
-- TENANT-SCOPED (forced RLS on app.current_tenant()) — reads/writes bind to database.{Run,}InTenantTx.
-- `overrides` is a map of canonical registry key -> raw JSON. One row per tenant. The repo does
-- read-merge-write in one tx + appends a version row.

-- name: GetTenantConfig :one
SELECT overrides, version
FROM config.tenant_settings
WHERE tenant_id = $1;

-- name: UpsertTenantConfig :exec
INSERT INTO config.tenant_settings (tenant_id, overrides, version, updated_by, updated_at)
VALUES ($1, $2, $3, $4, now())
ON CONFLICT (tenant_id)
DO UPDATE SET overrides  = EXCLUDED.overrides,
              version    = EXCLUDED.version,
              updated_by = EXCLUDED.updated_by,
              updated_at = now();

-- The tenant_settings_versions append/list/rollback all run through the generic AppendVersion/ListVersions/
-- Rollback helper (config_version_store.go, CFG.5) — no per-layer version queries here.
