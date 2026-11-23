-- Migration: config.platform_baseline_versions — version the Go L0 baseline (CFG.6 follow-up)
-- Purpose: The registry's defaults-of-record are the L0 floor, but they live in Go, so a deploy can
--   silently change them. This table records a new version whenever the baseline fingerprint changes
--   (startup computes customizations.BaselineFingerprint and inserts if it differs from the latest row),
--   preserving the full snapshot so an operator can assess what changed and re-pin prior values as
--   overrides (rollback). GLOBAL reference data (no tenant_id) → no RLS; append-only.
-- Date: 2026-10-30
--
-- Idempotent; migration_role-runnable (owns the config schema).

-- +goose Up
CREATE TABLE IF NOT EXISTS config.platform_baseline_versions (
    version     integer PRIMARY KEY,                 -- monotonic; app computes max+1 on change
    fingerprint text        NOT NULL,                -- sha256 hex of the registry's semantic shape
    snapshot    jsonb       NOT NULL,                -- full BaselineSnapshot() at this version
    created_at  timestamptz NOT NULL DEFAULT now()
);

-- Read + append for the app (startup records; the admin read lists). Authorization for the read is the
-- app-layer SystemAdminOnly middleware; the write is startup-only.
GRANT SELECT, INSERT ON config.platform_baseline_versions TO app_user;

-- +goose Down
DROP TABLE IF EXISTS config.platform_baseline_versions;
