-- Migration: normalize the config.* version tables (config consolidation CFG.5a)
-- Purpose: Bring the four config.* history tables in line with the template
--   (tenant.regulatory_profile_versions) ahead of the generic version helper:
--     1. add rolled_back_from (rollback provenance parity — the template + the old
--        tenant.* tables have it; the config.* ones dropped it);
--     2. make immutability explicit — REVOKE UPDATE, DELETE (append-only by intent,
--        not merely by omission);
--     3. fix the latent bug: config.country_profile_versions was granted SELECT only
--        (20261030181435), so the app role cannot append — grant INSERT (dormant until
--        the CFG.6 country write path, but wrong as-is).
--   See docs/proposals/architecture/config-versioning-unification.md.
-- Date: 2026-10-31
--
-- Idempotent; migration_role-runnable (owns the config schema).

-- +goose Up
ALTER TABLE config.platform_config_versions ADD COLUMN IF NOT EXISTS rolled_back_from integer;
ALTER TABLE config.country_profile_versions ADD COLUMN IF NOT EXISTS rolled_back_from integer;
ALTER TABLE config.tenant_settings_versions ADD COLUMN IF NOT EXISTS rolled_back_from integer;
ALTER TABLE config.entity_config_versions  ADD COLUMN IF NOT EXISTS rolled_back_from integer;

-- Append-only: history rows are never updated or deleted by the app.
REVOKE UPDATE, DELETE ON config.platform_config_versions FROM app_user;
REVOKE UPDATE, DELETE ON config.country_profile_versions FROM app_user;
REVOKE UPDATE, DELETE ON config.tenant_settings_versions FROM app_user;
REVOKE UPDATE, DELETE ON config.entity_config_versions  FROM app_user;

-- Fix the missing-INSERT-grant bug on the country version table.
GRANT INSERT ON config.country_profile_versions TO app_user;

COMMENT ON COLUMN config.entity_config_versions.rolled_back_from IS 'When change_kind=rollback: the version restored (rollback provenance). CFG.5.';

-- +goose Down
REVOKE INSERT ON config.country_profile_versions FROM app_user;
ALTER TABLE config.platform_config_versions DROP COLUMN IF EXISTS rolled_back_from;
ALTER TABLE config.country_profile_versions DROP COLUMN IF EXISTS rolled_back_from;
ALTER TABLE config.tenant_settings_versions DROP COLUMN IF EXISTS rolled_back_from;
ALTER TABLE config.entity_config_versions  DROP COLUMN IF EXISTS rolled_back_from;
