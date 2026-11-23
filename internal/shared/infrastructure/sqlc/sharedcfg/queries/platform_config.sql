-- config.platform_configs: L0 platform-default overrides (config consolidation CFG.1).
-- GLOBAL reference data — no RLS; reads bind to database.RunInSystemTx. The
-- PlatformConfigProvider falls back to the customizations-registry Default in code
-- when a key has no override row here.

-- name: GetPlatformConfig :one
SELECT value FROM config.platform_configs WHERE key = $1;

-- name: ListPlatformConfigs :many
SELECT key, value FROM config.platform_configs ORDER BY key;

-- === CFG.6 write path (platform-admin L0 overrides) =========================
-- The platform_config_versions append/list/rollback run through the generic AppendVersion/ListVersions/
-- Rollback helper (config_version_store.go, CFG.5) — no per-layer version queries here.

-- name: UpsertPlatformConfig :exec
INSERT INTO config.platform_configs (key, value, updated_by, updated_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (key) DO UPDATE
  SET value = EXCLUDED.value, updated_by = EXCLUDED.updated_by, updated_at = now();

-- name: DeletePlatformConfig :one
DELETE FROM config.platform_configs WHERE key = $1 RETURNING value;

-- === Go-baseline versioning =================================================

-- name: LockPlatformBaseline :exec
SELECT pg_advisory_xact_lock(hashtext('config.platform_baseline_versions'));

-- name: LatestPlatformBaseline :one
SELECT version, fingerprint, snapshot, created_at
FROM config.platform_baseline_versions ORDER BY version DESC LIMIT 1;

-- name: InsertPlatformBaseline :exec
INSERT INTO config.platform_baseline_versions (version, fingerprint, snapshot) VALUES ($1, $2, $3);

-- name: ListPlatformBaselines :many
SELECT version, fingerprint, snapshot, created_at
FROM config.platform_baseline_versions ORDER BY version DESC;
