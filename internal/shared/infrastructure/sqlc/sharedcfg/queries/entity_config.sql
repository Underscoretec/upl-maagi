-- config.entity_configs: L3 (entity) override store (config consolidation C2).
-- TENANT-SCOPED (forced RLS on app.current_tenant()) — reads/writes bind to
-- database.RunInTenantTx. `overrides` is a map of canonical registry key -> raw JSON.
-- The repo does read-merge-write in one tx + appends a version row.

-- name: GetEntityConfig :one
SELECT overrides, version
FROM config.entity_configs
WHERE tenant_id = $1 AND entity_type = $2 AND entity_id = $3;

-- name: UpsertEntityConfig :exec
INSERT INTO config.entity_configs (tenant_id, entity_type, entity_id, overrides, version, updated_by, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, now())
ON CONFLICT (tenant_id, entity_type, entity_id)
DO UPDATE SET overrides = EXCLUDED.overrides,
              version    = EXCLUDED.version,
              updated_by = EXCLUDED.updated_by,
              updated_at = now();

-- The entity_config_versions append/list/rollback all run through the generic AppendVersion/ListVersions/
-- Rollback helper (config_version_store.go, CFG.5) — no per-layer version queries here.
